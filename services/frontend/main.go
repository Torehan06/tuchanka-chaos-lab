package main

import (
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

var (
	frontendHostname = "unknown"
	backendURL       = "http://backend-service/data"
	client           = &http.Client{
		Timeout: 5 * time.Second,
	}
)

func init() {
	// Retrieve hostname
	if host, err := os.Hostname(); err == nil {
		frontendHostname = host
	}
	// Retrieve backend URL
	if val := os.Getenv("BACKEND_URL"); val != "" {
		backendURL = val
	}
}

type TemplateData struct {
	FrontendHostname string
}

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Tuchanka Chaos Lab</title>
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Outfit:wght@300;400;600;800&family=Space+Grotesk:wght@400;500;700&display=swap" rel="stylesheet">
    <style>
        :root {
            --bg-color: #0b0f19;
            --card-bg: rgba(17, 24, 39, 0.7);
            --card-border: rgba(255, 255, 255, 0.08);
            --accent-primary: #3b82f6;
            --accent-glow: rgba(59, 130, 246, 0.5);
            --accent-success: #10b981;
            --accent-error: #ef4444;
            --text-main: #f3f4f6;
            --text-muted: #9ca3af;
        }

        * {
            box-sizing: border-box;
            margin: 0;
            padding: 0;
        }

        body {
            font-family: 'Outfit', sans-serif;
            background-color: var(--bg-color);
            background-image: 
                radial-gradient(circle at 10% 20%, rgba(59, 130, 246, 0.08) 0%, transparent 40%),
                radial-gradient(circle at 90% 80%, rgba(139, 92, 246, 0.08) 0%, transparent 40%);
            color: var(--text-main);
            min-height: 100vh;
            display: flex;
            flex-direction: column;
            align-items: center;
            justify-content: center;
            padding: 20px;
            overflow-x: hidden;
        }

        .container {
            width: 100%;
            max-width: 600px;
            perspective: 1000px;
        }

        .card {
            background: var(--card-bg);
            backdrop-filter: blur(16px);
            -webkit-backdrop-filter: blur(16px);
            border: 1px solid var(--card-border);
            border-radius: 24px;
            padding: 40px;
            box-shadow: 0 20px 40px rgba(0, 0, 0, 0.3), 
                        inset 0 1px 0 rgba(255, 255, 255, 0.1);
            position: relative;
            overflow: hidden;
            transition: transform 0.3s ease, box-shadow 0.3s ease;
        }

        .card:hover {
            transform: translateY(-2px);
            box-shadow: 0 24px 48px rgba(0, 0, 0, 0.4), 
                        0 0 30px rgba(59, 130, 246, 0.15),
                        inset 0 1px 0 rgba(255, 255, 255, 0.15);
        }

        .card::before {
            content: '';
            position: absolute;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background: linear-gradient(135deg, rgba(255,255,255,0.05) 0%, rgba(255,255,255,0) 100%);
            pointer-events: none;
        }

        .header {
            text-align: center;
            margin-bottom: 35px;
        }

        .badge {
            display: inline-flex;
            align-items: center;
            gap: 8px;
            background: rgba(59, 130, 246, 0.15);
            border: 1px solid rgba(59, 130, 246, 0.3);
            color: #60a5fa;
            padding: 6px 14px;
            border-radius: 9999px;
            font-size: 0.85rem;
            font-weight: 600;
            letter-spacing: 0.05em;
            text-transform: uppercase;
            margin-bottom: 16px;
        }

        .pulse-dot {
            width: 8px;
            height: 8px;
            background-color: var(--accent-success);
            border-radius: 50%;
            box-shadow: 0 0 8px var(--accent-success);
            display: inline-block;
        }

        .pulse-active {
            animation: pulse-animation 2s infinite;
        }

        @keyframes pulse-animation {
            0% {
                transform: scale(0.95);
                box-shadow: 0 0 0 0 rgba(16, 185, 129, 0.7);
            }
            70% {
                transform: scale(1);
                box-shadow: 0 0 0 8px rgba(16, 185, 129, 0);
            }
            100% {
                transform: scale(0.95);
                box-shadow: 0 0 0 0 rgba(16, 185, 129, 0);
            }
        }

        h1 {
            font-family: 'Space Grotesk', sans-serif;
            font-size: 2.2rem;
            font-weight: 700;
            background: linear-gradient(135deg, #fff 0%, #a5b4fc 100%);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            letter-spacing: -0.02em;
        }

        .counter-section {
            display: flex;
            flex-direction: column;
            align-items: center;
            justify-content: center;
            margin: 40px 0;
            position: relative;
        }

        .counter-value {
            font-family: 'Space Grotesk', sans-serif;
            font-size: 6rem;
            font-weight: 800;
            line-height: 1;
            background: linear-gradient(180deg, #ffffff 30%, #3b82f6 100%);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            filter: drop-shadow(0 0 20px var(--accent-glow));
            transition: all 0.3s cubic-bezier(0.34, 1.56, 0.64, 1);
        }

        .counter-label {
            font-size: 0.95rem;
            text-transform: uppercase;
            letter-spacing: 0.1em;
            color: var(--text-muted);
            font-weight: 600;
            margin-top: 8px;
        }

        .stats-grid {
            display: grid;
            grid-template-columns: 1fr;
            gap: 16px;
            margin-top: 30px;
            border-top: 1px solid rgba(255, 255, 255, 0.05);
            padding-top: 30px;
        }

        .stat-item {
            background: rgba(255, 255, 255, 0.02);
            border: 1px solid rgba(255, 255, 255, 0.04);
            border-radius: 14px;
            padding: 16px 20px;
            display: flex;
            justify-content: space-between;
            align-items: center;
            transition: background 0.2s ease;
        }

        .stat-item:hover {
            background: rgba(255, 255, 255, 0.04);
        }

        .stat-label {
            font-size: 0.85rem;
            font-weight: 600;
            color: var(--text-muted);
            text-transform: uppercase;
            letter-spacing: 0.05em;
        }

        .stat-val {
            font-family: 'Space Grotesk', sans-serif;
            font-size: 1rem;
            font-weight: 500;
            color: #e5e7eb;
            background: rgba(255, 255, 255, 0.05);
            padding: 4px 10px;
            border-radius: 8px;
            max-width: 60%;
            overflow: hidden;
            text-overflow: ellipsis;
            white-space: nowrap;
        }

        .stat-val.code {
            font-family: 'Courier New', Courier, monospace;
            font-size: 0.9rem;
            color: #60a5fa;
        }

        .footer {
            text-align: center;
            margin-top: 24px;
            font-size: 0.8rem;
            color: var(--text-muted);
            letter-spacing: 0.02em;
        }

        .error-shake {
            animation: shake 0.4s ease;
        }

        @keyframes shake {
            0%, 100% { transform: translateX(0); }
            20%, 60% { transform: translateX(-6px); }
            40%, 80% { transform: translateX(6px); }
        }
    </style>
</head>
<body>

    <div class="container">
        <div class="card" id="main-card">
            <div class="header">
                <div class="badge" id="status-badge">
                    <span class="pulse-dot pulse-active" id="status-dot"></span>
                    <span id="status-text">Connected</span>
                </div>
                <h1>Tuchanka Chaos Lab</h1>
            </div>

            <div class="counter-section">
                <div class="counter-value" id="counter">--</div>
                <div class="counter-label">Total Requests</div>
            </div>

            <div class="stats-grid">
                <div class="stat-item">
                    <span class="stat-label">Frontend Host</span>
                    <span class="stat-val code">{{.FrontendHostname}}</span>
                </div>
                <div class="stat-item">
                    <span class="stat-label">Backend Host</span>
                    <span class="stat-val code" id="backend-host">--</span>
                </div>
                <div class="stat-item">
                    <span class="stat-label">Last Ping</span>
                    <span class="stat-val" id="timestamp">--</span>
                </div>
            </div>
        </div>

        <div class="footer">
            Powered by Go & Redis &bull; Auto-refreshing every 2s
        </div>
    </div>

    <script>
        const counterEl = document.getElementById('counter');
        const backendHostEl = document.getElementById('backend-host');
        const timestampEl = document.getElementById('timestamp');
        const statusBadge = document.getElementById('status-badge');
        const statusDot = document.getElementById('status-dot');
        const statusText = document.getElementById('status-text');
        const mainCard = document.getElementById('main-card');

        let lastCount = null;

        function setStatus(online, message = "Connected") {
            if (online) {
                statusDot.style.backgroundColor = 'var(--accent-success)';
                statusDot.style.boxShadow = '0 0 8px var(--accent-success)';
                statusDot.classList.add('pulse-active');
                statusText.textContent = message;
                statusBadge.style.background = 'rgba(16, 185, 129, 0.15)';
                statusBadge.style.borderColor = 'rgba(16, 185, 129, 0.3)';
                statusBadge.style.color = '#34d399';
            } else {
                statusDot.style.backgroundColor = 'var(--accent-error)';
                statusDot.style.boxShadow = '0 0 8px var(--accent-error)';
                statusDot.classList.remove('pulse-active');
                statusText.textContent = message;
                statusBadge.style.background = 'rgba(239, 68, 68, 0.15)';
                statusBadge.style.borderColor = 'rgba(239, 68, 68, 0.3)';
                statusBadge.style.color = '#f87171';
            }
        }

        async function fetchCount() {
            try {
                const response = await fetch('/api/count');
                if (!response.ok) {
                    throw new Error("HTTP Error " + response.status);
                }
                const data = await response.json();
                
                setStatus(true, "Connected");
                
                if (lastCount !== data.count) {
                    counterEl.style.transform = 'scale(1.1)';
                    setTimeout(() => {
                        counterEl.style.transform = 'scale(1)';
                    }, 150);
                    lastCount = data.count;
                }
                
                counterEl.textContent = data.count;
                backendHostEl.textContent = data.hostname || 'Unknown';
                
                if (data.timestamp) {
                    const date = new Date(data.timestamp);
                    timestampEl.textContent = date.toLocaleTimeString();
                } else {
                    timestampEl.textContent = 'N/A';
                }

            } catch (error) {
                console.error("Fetch failed:", error);
                setStatus(false, "Offline / Error");
                mainCard.classList.add('error-shake');
                setTimeout(() => {
                    mainCard.classList.remove('error-shake');
                }, 400);
            }
        }

        fetchCount();
        setInterval(fetchCount, 2000);
    </script>
</body>
</html>`

func main() {
	tmpl, err := template.New("index").Parse(htmlTemplate)
	if err != nil {
		log.Fatalf("Failed to parse HTML template: %v", err)
	}

	// Serve the interactive web page
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		data := TemplateData{
			FrontendHostname: frontendHostname,
		}
		if err := tmpl.Execute(w, data); err != nil {
			log.Printf("Error rendering template: %v", err)
		}
	})

	// Proxy endpoint
	http.HandleFunc("/api/count", func(w http.ResponseWriter, r *http.Request) {
		resp, err := client.Get(backendURL)
		if err != nil {
			log.Printf("Error requesting backend data from %s: %v", backendURL, err)
			http.Error(w, fmt.Sprintf("Backend service unavailable: %v", err), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		// Copy headers
		for k, vv := range resp.Header {
			for _, v := range vv {
				w.Header().Add(k, v)
			}
		}

		w.WriteHeader(resp.StatusCode)
		if _, err := io.Copy(w, resp.Body); err != nil {
			log.Printf("Error copying response body: %v", err)
		}
	})

	// Health endpoint for Kubernetes probes
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})


	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Frontend service starting on port %s (proxying to %s)", port, backendURL)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
