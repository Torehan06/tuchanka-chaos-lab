package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"encoding/base64"
	"golang.org/x/oauth2/google"
	container "google.golang.org/api/container/v1"
	"github.com/google/generative-ai-go/genai"
	"github.com/rs/cors"
	"google.golang.org/api/option"
	corev1 "k8s.io/api/core/v1"
	policyv1beta1 "k8s.io/api/policy/v1beta1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

var clientset *kubernetes.Clientset

func main() {
	// Initialize Kubernetes client using in-cluster or dynamic GKE config
	config, err := getK8sConfig()
	if err != nil {
		log.Fatalf("Failed to load Kubernetes config: %v", err)
	}

	// Initialize the Kubernetes clientset
	clientset, err = kubernetes.NewForConfig(config)
	if err != nil {
		log.Fatalf("Failed to create Kubernetes clientset: %v", err)
	}

	mux := http.NewServeMux()

	// Register API routes
	mux.HandleFunc("/api/pods", handleGetPods)
	mux.HandleFunc("/api/events", handleGetEvents)
	mux.HandleFunc("/api/nodes", handleGetNodes)
	mux.HandleFunc("/api/chaos", handlePostChaos)
	mux.HandleFunc("/api/analyze", handlePostAnalyze)

	// Fallback/Catch-all route for static files & client-side SPA routing
	mux.HandleFunc("/", handleStaticFiles)

	// Wrap entire mux with CORS AllowAll
	handler := cors.AllowAll().Handler(mux)

	log.Println("Tuchanka Dashboard listening on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

// Static file serving with index.html fallback for client-side routing
func handleStaticFiles(w http.ResponseWriter, r *http.Request) {
	path := filepath.Clean(r.URL.Path)

	// Reject raw api paths falling into static handler
	if strings.HasPrefix(path, "/api/") || path == "/api" {
		http.NotFound(w, r)
		return
	}

	localPath := filepath.Join("frontend/dist", path)

	info, err := os.Stat(localPath)
	if err != nil || info.IsDir() {
		// Fallback to index.html for client-side routing
		http.ServeFile(w, r, "frontend/dist/index.html")
		return
	}

	http.ServeFile(w, r, localPath)
}

type ContainerStatusInfo struct {
	Name         string `json:"name"`
	Ready        bool   `json:"ready"`
	RestartCount int32  `json:"restartCount"`
	State        string `json:"state"`
}

type PodInfo struct {
	Name              string                `json:"name"`
	Phase             string                `json:"phase"`
	NodeName          string                `json:"nodeName"`
	CreationTimestamp string                `json:"creationTimestamp"`
	ContainerStatuses []ContainerStatusInfo `json:"containerStatuses"`
}

// GET /api/pods
func handleGetPods(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	pods, err := clientset.CoreV1().Pods("tuchanka").List(ctx, metav1.ListOptions{})
	if err != nil {
		log.Printf("Failed to list pods: %v", err)
		http.Error(w, fmt.Sprintf("Failed to list pods: %v", err), http.StatusInternalServerError)
		return
	}

	var podList []PodInfo
	for _, p := range pods.Items {
		var cStatuses []ContainerStatusInfo
		for _, cs := range p.Status.ContainerStatuses {
			stateStr := deriveContainerState(cs.State)
			cStatuses = append(cStatuses, ContainerStatusInfo{
				Name:         cs.Name,
				Ready:        cs.Ready,
				RestartCount: cs.RestartCount,
				State:        stateStr,
			})
		}

		podList = append(podList, PodInfo{
			Name:              p.Name,
			Phase:             string(p.Status.Phase),
			NodeName:          p.Spec.NodeName,
			CreationTimestamp: p.CreationTimestamp.Time.Format(time.RFC3339),
			ContainerStatuses: cStatuses,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(podList)
}

func deriveContainerState(state corev1.ContainerState) string {
	if state.Running != nil {
		return "Running"
	}
	if state.Waiting != nil {
		reason := state.Waiting.Reason
		if reason == "" {
			reason = "Waiting"
		}
		return fmt.Sprintf("Waiting (%s)", reason)
	}
	if state.Terminated != nil {
		reason := state.Terminated.Reason
		if reason == "" {
			reason = "Terminated"
		}
		return fmt.Sprintf("Terminated (%s)", reason)
	}
	return "Unknown"
}

type EventInfo struct {
	Type               string `json:"type"`
	Reason             string `json:"reason"`
	Message            string `json:"message"`
	InvolvedObjectName string `json:"involvedObjectName"`
	Count              int32  `json:"count"`
	LastTimestamp      string `json:"lastTimestamp"`
}

// GET /api/events
func handleGetEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	events, err := clientset.CoreV1().Events("tuchanka").List(ctx, metav1.ListOptions{})
	if err != nil {
		log.Printf("Failed to list events: %v", err)
		http.Error(w, fmt.Sprintf("Failed to list events: %v", err), http.StatusInternalServerError)
		return
	}

	// Sort events descending by LastTimestamp
	sort.Slice(events.Items, func(i, j int) bool {
		return events.Items[i].LastTimestamp.Time.After(events.Items[j].LastTimestamp.Time)
	})

	// Limit to first 50
	limit := 50
	if len(events.Items) < 50 {
		limit = len(events.Items)
	}
	slicedItems := events.Items[:limit]

	var eventList []EventInfo
	for _, e := range slicedItems {
		eventList = append(eventList, EventInfo{
			Type:               e.Type,
			Reason:             e.Reason,
			Message:            e.Message,
			InvolvedObjectName: e.InvolvedObject.Name,
			Count:              e.Count,
			LastTimestamp:      e.LastTimestamp.Time.Format(time.RFC3339),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(eventList)
}

type NodeConditionInfo struct {
	Type   string `json:"type"`
	Status string `json:"status"`
}

type NodeInfo struct {
	Name           string              `json:"name"`
	Unschedulable  bool                `json:"unschedulable"`
	Conditions     []NodeConditionInfo `json:"conditions"`
	PodCount       int                 `json:"podCount"`
}

// GET /api/nodes
func handleGetNodes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	nodes, err := clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		log.Printf("Failed to list nodes: %v", err)
		http.Error(w, fmt.Sprintf("Failed to list nodes: %v", err), http.StatusInternalServerError)
		return
	}

	pods, err := clientset.CoreV1().Pods("tuchanka").List(ctx, metav1.ListOptions{})
	if err != nil {
		log.Printf("Failed to list pods for node count: %v", err)
		http.Error(w, fmt.Sprintf("Failed to list pods: %v", err), http.StatusInternalServerError)
		return
	}

	// Count pods per node
	podCounts := make(map[string]int)
	for _, p := range pods.Items {
		if p.Spec.NodeName != "" {
			podCounts[p.Spec.NodeName]++
		}
	}

	var nodeList []NodeInfo
	for _, n := range nodes.Items {
		var conds []NodeConditionInfo
		for _, c := range n.Status.Conditions {
			conds = append(conds, NodeConditionInfo{
				Type:   string(c.Type),
				Status: string(c.Status),
			})
		}

		nodeList = append(nodeList, NodeInfo{
			Name:          n.Name,
			Unschedulable: n.Spec.Unschedulable,
			Conditions:    conds,
			PodCount:      podCounts[n.Name],
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(nodeList)
}

type ChaosRequest struct {
	Action string `json:"action"`
}

// POST /api/chaos
func handlePostChaos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ChaosRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Failed to parse request body: %v", err), http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	w.Header().Set("Content-Type", "application/json")

	switch req.Action {
	case "kill_pod":
		pods, err := clientset.CoreV1().Pods("tuchanka").List(ctx, metav1.ListOptions{
			LabelSelector: "app=backend",
		})
		if err != nil {
			log.Printf("Failed to list backend pods: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if len(pods.Items) == 0 {
			http.Error(w, "no backend pods found", http.StatusNotFound)
			return
		}

		rand.Seed(time.Now().UnixNano())
		idx := rand.Intn(len(pods.Items))
		podName := pods.Items[idx].Name

		err = clientset.CoreV1().Pods("tuchanka").Delete(ctx, podName, metav1.DeleteOptions{})
		if err != nil {
			log.Printf("Failed to delete pod %s: %v", podName, err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{"deleted": podName})

	case "starve_cpu":
		patchBytes := []byte(`{
			"spec": {
				"template": {
					"spec": {
						"containers": [
							{
								"name": "cpu-stressor",
								"image": "busybox:latest",
								"command": ["sh", "-c", "while true; do :; done"],
								"resources": {
									"requests": {
										"cpu": "200m"
									}
								}
							}
						]
					}
				}
			}
		}`)

		_, err := clientset.AppsV1().Deployments("tuchanka").Patch(ctx, "backend-service", types.StrategicMergePatchType, patchBytes, metav1.PatchOptions{})
		if err != nil {
			log.Printf("Failed to patch starve_cpu on backend deployment: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{"patched": "backend"})

	case "break_health":
		patchBytes := []byte(`{
			"spec": {
				"template": {
					"spec": {
						"containers": [
							{
								"name": "backend",
								"env": [
									{
										"name": "BREAK_HEALTH",
										"value": "true"
									}
								]
							}
						]
					}
				}
			}
		}`)

		_, err := clientset.AppsV1().Deployments("tuchanka").Patch(ctx, "backend-service", types.StrategicMergePatchType, patchBytes, metav1.PatchOptions{})
		if err != nil {
			log.Printf("Failed to patch break_health on backend deployment: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{"patched": "backend"})

	case "drain_node":
		nodes, err := clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
		if err != nil {
			log.Printf("Failed to list nodes for drain: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var targetNode string
		for _, node := range nodes.Items {
			if !node.Spec.Unschedulable {
				targetNode = node.Name
				break
			}
		}

		if targetNode == "" {
			http.Error(w, "no schedulable nodes found to drain", http.StatusNotFound)
			return
		}

		// Cordon: patch unschedulable = true
		cordonPatch := []byte(`{"spec":{"unschedulable":true}}`)
		_, err = clientset.CoreV1().Nodes().Patch(ctx, targetNode, types.MergePatchType, cordonPatch, metav1.PatchOptions{})
		if err != nil {
			log.Printf("Failed to cordon node %s: %v", targetNode, err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// List all pods in namespace tuchanka on that node
		pods, err := clientset.CoreV1().Pods("tuchanka").List(ctx, metav1.ListOptions{
			FieldSelector: fmt.Sprintf("spec.nodeName=%s", targetNode),
		})
		if err != nil {
			log.Printf("Failed to list pods on cordoned node %s: %v", targetNode, err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var evicted []string
		var skipped []string

		for _, pod := range pods.Items {
			evictObj := &policyv1beta1.Eviction{
				ObjectMeta: metav1.ObjectMeta{
					Name:      pod.Name,
					Namespace: "tuchanka",
				},
				DeleteOptions: &metav1.DeleteOptions{},
			}

			err = clientset.CoreV1().Pods("tuchanka").Evict(ctx, evictObj)
			if err != nil {
				log.Printf("Eviction of pod %s blocked or failed: %v", pod.Name, err)
				skipped = append(skipped, pod.Name)
			} else {
				evicted = append(evicted, pod.Name)
			}
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"cordoned": targetNode,
			"evicted":  evicted,
			"skipped":  skipped,
		})

	case "restore":
		// Fetch current backend deployment
		dep, err := clientset.AppsV1().Deployments("tuchanka").Get(ctx, "backend-service", metav1.GetOptions{})
		if err != nil {
			log.Printf("Failed to get backend deployment for restore: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Modify deployment containers in-memory
		var newContainers []corev1.Container
		for _, c := range dep.Spec.Template.Spec.Containers {
			if c.Name == "cpu-stressor" {
				continue
			}
			if c.Name == "backend" {
				var newEnv []corev1.EnvVar
				for _, envVar := range c.Env {
					if envVar.Name != "BREAK_HEALTH" {
						newEnv = append(newEnv, envVar)
					}
				}
				c.Env = newEnv
			}
			newContainers = append(newContainers, c)
		}
		dep.Spec.Template.Spec.Containers = newContainers

		_, err = clientset.AppsV1().Deployments("tuchanka").Update(ctx, dep, metav1.UpdateOptions{})
		if err != nil {
			log.Printf("Failed to update backend deployment for restore: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// List nodes and uncordon them
		nodes, err := clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
		if err != nil {
			log.Printf("Failed to list nodes for restore: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var uncordoned []string
		for _, node := range nodes.Items {
			if node.Spec.Unschedulable {
				uncordonPatch := []byte(`{"spec":{"unschedulable":false}}`)
				_, err = clientset.CoreV1().Nodes().Patch(ctx, node.Name, types.MergePatchType, uncordonPatch, metav1.PatchOptions{})
				if err != nil {
					log.Printf("Failed to uncordon node %s: %v", node.Name, err)
				} else {
					uncordoned = append(uncordoned, node.Name)
				}
			}
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"restored":    true,
			"uncordoned": uncordoned,
		})

	default:
		http.Error(w, fmt.Sprintf("Unknown action: %s", req.Action), http.StatusBadRequest)
	}
}

type AnalyzeRequest struct {
	Events []json.RawMessage `json:"events"`
	Pods   []json.RawMessage `json:"pods"`
	Action string            `json:"action"`
}

// POST /api/analyze
func handlePostAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req AnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Failed to parse request body: %v", err), http.StatusBadRequest)
		return
	}

	eventsJSON, err := json.MarshalIndent(req.Events, "", "  ")
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to marshal events: %v", err), http.StatusInternalServerError)
		return
	}

	podsJSON, err := json.MarshalIndent(req.Pods, "", "  ")
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to marshal pods: %v", err), http.StatusInternalServerError)
		return
	}

	prompt := fmt.Sprintf("Action invoked: [%s]\n\nCurrent pod states:\n%s\n\nRecent cluster events:\n%s", req.Action, string(podsJSON), string(eventsJSON))

	ctx := context.Background()
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Println("Error: GEMINI_API_KEY environment variable is not set")
		http.Error(w, "GEMINI_API_KEY environment variable is not set", http.StatusInternalServerError)
		return
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		log.Printf("Failed to create generative AI client: %v", err)
		http.Error(w, fmt.Sprintf("Failed to create Gemini client: %v", err), http.StatusInternalServerError)
		return
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-2.0-flash")
	model.SystemInstruction = &genai.Content{
		Parts: []genai.Part{
			genai.Text("You are EDI, the AI of the cruiser orbiting Tuchanka. You are observing a Krogan warrior trial in the cluster below. Given these cluster events and pod states, write a Mass Effect Codex entry explaining: what trial was invoked, how the cluster responded and why, and what Kubernetes primitive this demonstrates. Format your response with a title line, a classification line, and three short paragraphs. Be specific about pod names and timing. Speak with calm clinical precision — you are an AI observing organic chaos."),
		},
	}

	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		log.Printf("Failed to generate content: %v", err)
		http.Error(w, fmt.Sprintf("Gemini generation failed: %v", err), http.StatusInternalServerError)
		return
	}

	var summaryText string
	if len(resp.Candidates) > 0 && resp.Candidates[0].Content != nil && len(resp.Candidates[0].Content.Parts) > 0 {
		if textPart, ok := resp.Candidates[0].Content.Parts[0].(genai.Text); ok {
			summaryText = string(textPart)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"summary": summaryText})
}

func getK8sConfig() (*rest.Config, error) {
	ctx := context.Background()

	// Try InClusterConfig first
	if config, err := rest.InClusterConfig(); err == nil {
		log.Println("Using InClusterConfig")
		return config, nil
	}

	log.Println("InClusterConfig failed, attempting GKE API discovery...")

	// Create GKE client
	gkeService, err := container.NewService(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create GKE container service client: %w", err)
	}

	projectID := os.Getenv("PROJECT_ID")
	if projectID == "" {
		projectID = "gen-lang-client-0933270009"
	}
	zone := os.Getenv("ZONE")
	if zone == "" {
		zone = "us-central1"
	}
	clusterName := os.Getenv("CLUSTER_NAME")
	if clusterName == "" {
		clusterName = "tuchanka-cluster"
	}

	clusterPath := fmt.Sprintf("projects/%s/locations/%s/clusters/%s", projectID, zone, clusterName)
	log.Printf("Fetching GKE cluster details: %s", clusterPath)

	cluster, err := gkeService.Projects.Locations.Clusters.Get(clusterPath).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get GKE cluster details: %w", err)
	}

	endpoint := cluster.Endpoint
	caCertBase64 := cluster.MasterAuth.ClusterCaCertificate

	caCert, err := base64.StdEncoding.DecodeString(caCertBase64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode cluster CA cert: %w", err)
	}

	// Get TokenSource
	ts, err := google.DefaultTokenSource(ctx, "https://www.googleapis.com/auth/cloud-platform")
	if err != nil {
		return nil, fmt.Errorf("failed to get default token source: %w", err)
	}

	config := &rest.Config{
		Host: "https://" + endpoint,
		TLSClientConfig: rest.TLSClientConfig{
			CAData: caCert,
		},
	}

	// Add dynamic bearer token injection
	config.WrapTransport = func(rt http.RoundTripper) http.RoundTripper {
		return &tokenAuthRoundTripper{
			tokenSource: ts,
			rt:          rt,
		}
	}

	return config, nil
}

type tokenAuthRoundTripper struct {
	tokenSource google.TokenSource
	rt          http.RoundTripper
}

func (t *tokenAuthRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	token, err := t.tokenSource.Token()
	if err != nil {
		return nil, fmt.Errorf("failed to get OAuth token: %w", err)
	}

	newReq := req.Clone(req.Context())
	newReq.Header.Set("Authorization", "Bearer "+token.AccessToken)
	return t.rt.RoundTrip(newReq)
}
