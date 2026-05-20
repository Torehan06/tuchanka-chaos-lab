import React, { useState, useEffect, useRef } from 'react';
import axios from 'axios';

// Subcomponents definitions

function ChaosButton({ label, sublabel, action, borderColor, disabled, spinning, onClick }) {
  const [hovered, setHovered] = useState(false);
  
  const buttonStyle = {
    borderColor: borderColor,
    color: borderColor,
    backgroundColor: hovered ? `${borderColor}26` : 'transparent',
  };

  return (
    <button
      className="chaos-btn"
      style={buttonStyle}
      disabled={disabled}
      onClick={() => onClick(action)}
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
    >
      <svg className={`reticle-svg ${spinning ? 'spinning' : ''}`} viewBox="0 0 14 14">
        <path d="M 2 8 A 6 6 0 0 1 8 2" stroke={borderColor} strokeWidth="1.5" fill="none" />
        <path d="M 4 10 A 6 6 0 0 1 10 4" stroke={borderColor} strokeWidth="1.5" fill="none" />
      </svg>
      <div className="chaos-btn-content">
        {label}
        <span className="chaos-btn-sublabel">{sublabel}</span>
      </div>
    </button>
  );
}

function PodCard({ name, phase, containerStatuses, nodeName, restartCount, status, isKIA, isBloodRage }) {
  const diamonds = '◆'.repeat(Math.min(restartCount, 4));
  const remainder = restartCount > 4 ? ` +${restartCount - 4}` : '';

  let badgeClass = 'pod-status-badge ';
  let badgeText = '';

  if (isKIA) {
    badgeClass += 'kia-badge';
    badgeText = 'KIA';
  } else if (isBloodRage) {
    badgeClass += 'blood-rage';
    badgeText = 'BLOOD RAGE';
  } else if (phase === 'Running') {
    badgeClass += 'combat-ready';
    badgeText = 'COMBAT READY';
  } else if (phase === 'Pending') {
    badgeClass += 'mustering';
    badgeText = 'MUSTERING';
  } else if (phase === 'Terminating' || status.includes('Terminated') || status.includes('Terminating')) {
    badgeClass += 'falling';
    badgeText = 'FALLING';
  } else {
    badgeClass += 'combat-ready';
    badgeText = phase.toUpperCase();
  }

  return (
    <div className={`pod-card ${isKIA ? 'kia' : ''} ${isBloodRage ? 'blood-rage' : ''}`}>
      <h4 className="pod-name">{name}</h4>
      <div className={badgeClass}>{badgeText}</div>
      <div className="pod-restarts">
        RESTARTS: {diamonds ? <span style={{ color: '#ff6b35' }}>{diamonds}</span> : 'NONE'}
        {remainder && <span style={{ color: '#ff6b35', fontSize: '0.85rem' }}>{remainder}</span>}
      </div>
      <div className="pod-node-name">NODE: {nodeName || 'UNKNOWN'}</div>
    </div>
  );
}

function EventCard({ event, index, isNew }) {
  const OPERATIVES = [
    'NIFTU', 'PADOK', 'MORDIN', 'KIRRAHE', 'RENTOLA', 
    'ANOLEIS', 'LORIK', 'CHORBAN', 'RANA', 'TELA', 
    'DALATRASS', 'VEETOR', 'ZAAL', 'PROPHET', 'JAHLEED', 
    'BAYNHAM', 'SEKAT', 'MAELON', 'MELN', 'SOLU'
  ];
  
  const operativeName = OPERATIVES[index % 20];

  let formattedTime = '00:00:00';
  if (event.lastTimestamp) {
    try {
      const date = new Date(event.lastTimestamp);
      formattedTime = date.toTimeString().split(' ')[0];
    } catch (e) {
      console.error(e);
    }
  }

  let badgeClass = 'event-reason-badge ';
  const reason = event.reason || '';
  if (['Killing', 'BackOff', 'Failed'].includes(reason)) {
    badgeClass += 'critical';
  } else if (['Scheduled', 'Started', 'Pulled', 'Created'].includes(reason)) {
    badgeClass += 'success';
  } else if (['Scaled', 'ScalingReplicaSet'].includes(reason)) {
    badgeClass += 'scaling';
  } else {
    badgeClass += 'default';
  }

  const charCount = event.message ? event.message.length : 0;
  const duration = `${charCount * 8}ms`;
  const typewriterStyle = isNew ? {
    display: 'inline-block',
    overflow: 'hidden',
    whiteSpace: 'nowrap',
    animation: `typewriter-anim ${duration} steps(${charCount}, end) forwards`,
    width: '0'
  } : {};

  return (
    <div className="event-card">
      <p className="event-header">
        STG REPORT // {event.type?.toUpperCase()} // {formattedTime}
      </p>
      <p className="event-operative">OPERATIVE {operativeName} //</p>
      <div className={badgeClass}>{reason.toUpperCase()}</div>
      <p 
        className={isNew ? "event-message typewriter" : "event-message"} 
        style={typewriterStyle}
      >
        {event.message}
      </p>
      <div className="event-object">TARGET: {event.involvedObjectName}</div>
    </div>
  );
}

// Helper to parse Codex entry
const parseCodex = (entry) => {
  if (!entry) return null;
  const lines = entry.split('\n').map(l => l.trim()).filter(l => l !== '');
  if (lines.length === 0) return null;

  let title = lines[0];
  let classification = '';
  const paragraphs = [];

  if (lines.length > 1) {
    classification = lines[1];
  }
  for (let i = 2; i < lines.length && paragraphs.length < 3; i++) {
    paragraphs.push(lines[i]);
  }

  return { title, classification, paragraphs };
};

export default function App() {
  // Required states
  const [pods, setPods] = useState([]);
  const [events, setEvents] = useState([]);
  const [nodes, setNodes] = useState([]);
  const [codexEntry, setCodexEntry] = useState('');
  const [codexTimestamp, setCodexTimestamp] = useState('');
  const [codexLoading, setCodexLoading] = useState(false);
  const [chaosLoading, setChaosLoading] = useState(false);
  const [lastUpdated, setLastUpdated] = useState('');
  const [recentlyKilledPods, setRecentlyKilledPods] = useState({});
  const [chaosHistory, setChaosHistory] = useState([]);
  const [bloodRage, setBloodRage] = useState(false);

  // Custom UI states
  const [flashActive, setFlashActive] = useState(false);
  const [parallaxStyle, setParallaxStyle] = useState({ transform: 'translate(0px, 0px)' });

  // Refs for tracking and element hooks
  const previousEventsRef = useRef([]);
  const prevBloodRageRef = useRef(false);
  const asariPanelRef = useRef(null);

  // Fetch functions with robust updating logic
  const fetchPods = async () => {
    try {
      const res = await axios.get('/api/pods');
      const latestPods = res.data || [];
      setPods(latestPods);
      setLastUpdated(new Date().toLocaleTimeString());
      return latestPods;
    } catch (err) {
      console.error("Error fetching pods:", err);
    }
  };

  const fetchEvents = async () => {
    try {
      const res = await axios.get('/api/events');
      const latestEvents = res.data || [];
      setEvents(latestEvents);
      return latestEvents;
    } catch (err) {
      console.error("Error fetching events:", err);
    }
  };

  const fetchNodes = async () => {
    try {
      const res = await axios.get('/api/nodes');
      const latestNodes = res.data || [];
      setNodes(latestNodes);
      return latestNodes;
    } catch (err) {
      console.error("Error fetching nodes:", err);
    }
  };

  // 1. Polling and Mount logic
  useEffect(() => {
    // Initial fetch immediately
    fetchPods();
    fetchEvents();
    fetchNodes();

    // Start intervals
    const podsInterval = setInterval(() => {
      fetchPods();
    }, 5000);

    const eventsInterval = setInterval(() => {
      fetchEvents();
    }, 5000);

    const nodesInterval = setInterval(() => {
      fetchNodes();
    }, 30000);

    return () => {
      clearInterval(podsInterval);
      clearInterval(eventsInterval);
      clearInterval(nodesInterval);
    };
  }, []);

  // 2. Compute bloodRage whenever pods or events updates
  useEffect(() => {
    const now = new Date();
    
    // Check if any pod container status includes 'CrashLoopBackOff'
    const hasCrashLoopPod = pods.some(p => 
      p.containerStatuses && p.containerStatuses.some(cs => cs.state?.includes('CrashLoopBackOff'))
    );

    // Check if events from the last 60 seconds contain > 3 events with reason 'BackOff'
    const backOffEvents = events.filter(e => {
      const timestamp = new Date(e.lastTimestamp);
      const isBackOff = e.reason === 'BackOff';
      const isRecent = (now - timestamp) <= 60000;
      return isBackOff && isRecent;
    });
    
    const hasBackOffEvents = backOffEvents.length > 3;
    const isRage = hasCrashLoopPod || hasBackOffEvents;
    setBloodRage(isRage);
  }, [pods, events]);

  // 3. Trigger full-screen red flash on bloodRage false -> true transition
  useEffect(() => {
    if (bloodRage && !prevBloodRageRef.current) {
      setFlashActive(true);
      const timer = setTimeout(() => {
        setFlashActive(false);
      }, 500);
      return () => clearTimeout(timer);
    }
    prevBloodRageRef.current = bloodRage;
  }, [bloodRage]);

  // 4. Update recentlyKilledPods to clean up items older than 10000ms
  useEffect(() => {
    const interval = setInterval(() => {
      setRecentlyKilledPods(prev => {
        const next = { ...prev };
        const now = Date.now();
        let changed = false;
        for (const [name, timestamp] of Object.entries(next)) {
          if (now - timestamp > 10000) {
            delete next[name];
            changed = true;
          }
        }
        return changed ? next : prev;
      });
    }, 1000);

    return () => clearInterval(interval);
  }, []);

  // 5. Track previous events in ref for typewriter triggers
  useEffect(() => {
    previousEventsRef.current = events;
  }, [events]);

  // 6. Asari panel mousemove parallax
  useEffect(() => {
    const handleMouseMove = (e) => {
      const offsetX = (e.clientX / window.innerWidth - 0.5) * 16;
      const offsetY = (e.clientY / window.innerHeight - 0.5) * 16;
      setParallaxStyle({
        transform: `translate(${offsetX}px, ${offsetY}px)`
      });
    };

    const panel = asariPanelRef.current;
    if (panel) {
      panel.addEventListener('mousemove', handleMouseMove);
    }
    return () => {
      if (panel) {
        panel.removeEventListener('mousemove', handleMouseMove);
      }
    };
  }, []);

  // 7. Chaos orchestration
  const handleChaos = async (action) => {
    setChaosLoading(true);
    try {
      const resChaos = await axios.post('/api/chaos', { action });
      
      if (action === 'kill_pod' && resChaos.data?.deleted) {
        setRecentlyKilledPods(prev => ({
          ...prev,
          [resChaos.data.deleted]: Date.now()
        }));
      }

      // Single fetch for pods and events immediately
      const [latestPods, latestEvents] = await Promise.all([
        fetchPods(),
        fetchEvents()
      ]);

      // Post analysis request
      setCodexLoading(true);
      const resAnalyze = await axios.post('/api/analyze', {
        action: action,
        pods: latestPods || pods,
        events: latestEvents || events
      });

      const summary = resAnalyze.data?.summary || '';
      setCodexEntry(summary);
      setCodexTimestamp(new Date().toLocaleTimeString());

      // Extract first sentence for historical records
      let ediSentence = '';
      if (summary) {
        const match = summary.trim().match(/^[^.!?]+[.!?]/);
        ediSentence = match ? match[0] : summary.split('\n')[0];
      }

      // Add to chaosHistory (oldest first, to be reversed when rendering)
      const historyEntry = {
        timestamp: new Date().toLocaleTimeString(),
        action: action,
        podName: action === 'kill_pod' ? (resChaos.data?.deleted || 'Unknown pod') : '',
        recoveryNote: '',
        ediSentence: ediSentence
      };
      setChaosHistory(prev => [...prev, historyEntry]);

    } catch (err) {
      console.error("Chaos action execution failed:", err);
    } finally {
      setCodexLoading(false);
      setChaosLoading(false);
    }
  };

  const handleReset = async () => {
    await handleChaos('restore');
    setChaosHistory([]);
  };

  // Compile final roster combining current pods and recentlyKilledPods
  const allPods = [...pods];
  Object.keys(recentlyKilledPods).forEach(killedName => {
    if (!pods.some(p => p.name === killedName)) {
      allPods.push({
        name: killedName,
        phase: 'KIA',
        containerStatuses: [],
        nodeName: 'UNKNOWN',
        restartCount: 0,
        isKIA: true,
        isBloodRage: false
      });
    }
  });

  const parsedCodex = parseCodex(codexEntry);
  const classificationText = parsedCodex?.classification || `CODEX ENTRY // TUCHANKA SYSTEMS // ${codexTimestamp || 'UPLINK BASELINE'}`;

  return (
    <div className="layout-wrapper">
      {/* Background cracks pulse */}
      <div className="ambient-cracks-container">
        <div className="crack-line crack-line-1" />
        <div className="crack-line crack-line-2" />
        <div className="crack-line crack-line-3" />
        <div className="crack-line crack-line-4" />
        <div className="crack-line crack-line-5" />
        <div className="crack-line crack-line-6" />
      </div>

      {/* Red flash overlay */}
      <div className={`flash-overlay ${flashActive ? 'active' : ''}`} />

      {/* Top bar */}
      <header className="top-bar">
        <div className="top-bar-left">
          <svg className="clan-sigil" viewBox="0 0 40 40">
            <rect className="sigil-rect" x="15" y="5" width="10" height="10" transform="rotate(45 20 10)" />
            <rect className="sigil-rect" x="5" y="15" width="10" height="10" transform="rotate(45 10 20)" />
            <rect className="sigil-rect" x="25" y="15" width="10" height="10" transform="rotate(45 30 20)" />
            <rect className="sigil-rect" x="15" y="25" width="10" height="10" transform="rotate(45 20 30)" />
          </svg>
          <h1 className="top-bar-title">TUCHANKA PROVING GROUNDS // CLAN URDNOT CLUSTER TRIALS</h1>
        </div>
        <div className="top-bar-right">
          <div className={`status-badge ${bloodRage ? 'rage' : 'stable'}`}>
            {bloodRage ? 'BLOOD RAGE ACTIVE' : 'STABLE'}
          </div>
          <div className="uplink-timestamp">UPLINK: [{lastUpdated || 'CONNECTING...'}]</div>
        </div>
      </header>

      {/* Chaos Control Strip - Turian Panel */}
      <section className="chaos-strip">
        <ChaosButton 
          label="RITE OF COMBAT" 
          sublabel="kubectl delete pod" 
          action="kill_pod" 
          borderColor="#4fc3f7" 
          disabled={chaosLoading}
          spinning={chaosLoading}
          onClick={handleChaos}
        />
        <ChaosButton 
          label="STARVATION TRIAL" 
          sublabel="patch deployment sidecar" 
          action="starve_cpu" 
          borderColor="#ffb300" 
          disabled={chaosLoading}
          spinning={chaosLoading}
          onClick={handleChaos}
        />
        <ChaosButton 
          label="CORRUPTED RITE" 
          sublabel="patch env BREAK_HEALTH=true" 
          action="break_health" 
          borderColor="#ffb300" 
          disabled={chaosLoading}
          spinning={chaosLoading}
          onClick={handleChaos}
        />
        <ChaosButton 
          label="EXILE PROTOCOL" 
          sublabel="cordon node + evict pods" 
          action="drain_node" 
          borderColor="#ef5350" 
          disabled={chaosLoading}
          spinning={chaosLoading}
          onClick={handleChaos}
        />
        <ChaosButton 
          label="BLOOD RAGE SUPPRESSION" 
          sublabel="restore baseline" 
          action="restore" 
          borderColor="#66bb6a" 
          disabled={chaosLoading}
          spinning={chaosLoading}
          onClick={handleChaos}
        />
      </section>

      {/* Main three columns area */}
      <main className="main-columns">
        {/* Left Column - Krogan Panel */}
        <section className="column-krogan">
          <h2 className={`panel-header-krogan ${bloodRage ? 'rage-active' : ''}`}>
            WARRIOR ROSTER // CLAN URDNOT
          </h2>
          <div className="pod-list">
            {allPods.map((p) => {
              // Calculate aggregate restart count
              const restarts = p.containerStatuses 
                ? p.containerStatuses.reduce((acc, c) => acc + (c.restartCount || 0), 0) 
                : (p.restartCount || 0);

              // Calculate isBloodRage based on containerState Wait reason
              const isPodRage = p.containerStatuses 
                ? p.containerStatuses.some(cs => cs.state?.includes('CrashLoopBackOff')) 
                : false;

              // Derive overall status string
              let derivedStatus = p.phase || 'Unknown';
              if (p.isKIA) {
                derivedStatus = 'KIA';
              } else if (isPodRage) {
                derivedStatus = 'CrashLoopBackOff';
              }

              return (
                <PodCard
                  key={p.name}
                  name={p.name}
                  phase={p.phase}
                  containerStatuses={p.containerStatuses}
                  nodeName={p.nodeName}
                  restartCount={restarts}
                  status={derivedStatus}
                  isKIA={p.isKIA || false}
                  isBloodRage={isPodRage}
                />
              );
            })}
            {allPods.length === 0 && (
              <p style={{ color: '#8a6a4a', fontStyle: 'italic' }}>No warriors currently in the proving grounds.</p>
            )}
          </div>
        </section>

        {/* Middle Column - Salarian Panel */}
        <section className="column-salarian">
          <h2 className="panel-header-salarian">STG FIELD REPORTS // TUCHANKA OBSERVATION POST</h2>
          <div className="event-list" style={{ flex: 1, overflowY: 'auto' }}>
            {events.map((e, idx) => {
              // Determine if event is new compared to the previous events poll
              const isNew = previousEventsRef.current && previousEventsRef.current.length > 0
                ? !previousEventsRef.current.some(prev => prev.lastTimestamp === e.lastTimestamp && prev.message === e.message)
                : false;

              return (
                <EventCard 
                  key={`${e.lastTimestamp}-${idx}`}
                  event={e} 
                  index={idx} 
                  isNew={isNew} 
                />
              );
            })}
            {events.length === 0 && (
              <p style={{ color: '#4a7a50', fontStyle: 'italic' }}>Monitoring extranet channels... no reports recorded.</p>
            )}
          </div>
        </section>

        {/* Right Column - Asari Panel */}
        <section className="column-asari" ref={asariPanelRef}>
          <div className="asari-shimmer" style={parallaxStyle} />
          
          <h2 className="panel-header-asari">EDI // CODEX UPLINK // THESSIA CONSULATE OBSERVER</h2>
          
          <div className="codex-content-area">
            {codexLoading ? (
              <div className="codex-uplink-active">UPLINK ACTIVE...</div>
            ) : parsedCodex ? (
              <div className="codex-body" style={{ position: 'relative', zIndex: 1 }}>
                <div className="codex-classification-bar">
                  <p className="codex-classification-text">{classificationText}</p>
                </div>
                <h3 className="codex-title">{parsedCodex.title}</h3>
                {parsedCodex.paragraphs.map((p, idx) => (
                  <p 
                    key={idx} 
                    className="codex-p" 
                    style={{ animationDelay: `${0.3 * idx}s` }}
                  >
                    {p}
                  </p>
                ))}
                
                <div className="codex-footer">
                  <span>This entry has been filed to the Extranet Archives. Classification: TUCHANKA OPERATIONS.</span>
                  <span className="codex-footer-line">EDI — AI OBSERVING TUCHANKA</span>
                </div>
              </div>
            ) : (
              <p style={{ color: '#5a4a7a', fontStyle: 'italic', position: 'relative', zIndex: 1 }}>
                Codex offline. Select a Chaos action or trigger manual analysis to fetch EDI codex uplink data.
              </p>
            )}
          </div>

          <button 
            className="codex-btn"
            disabled={codexLoading || chaosLoading}
            onClick={() => handleChaos('restore')} // Manual analyze button or restore to trigger
            style={{ width: '100%' }}
          >
            REQUEST CODEX ENTRY
          </button>
        </section>
      </main>

      {/* Bottom Strip - Node Status Row */}
      <footer className="node-status-strip">
        <div className="node-status-title">TACTICAL OVERLAY // NODE STATUS</div>
        {nodes.map((node) => (
          <div className="node-card" key={node.name}>
            <h4 className="node-name">{node.name}</h4>
            <div className={`node-status-text ${node.unschedulable ? 'cordoned' : 'schedulable'}`}>
              {node.unschedulable ? 'CORDONED' : 'SCHEDULABLE'}
            </div>
            <p className="node-pods-count">PODS: {node.podCount}</p>
          </div>
        ))}
        {nodes.length === 0 && (
          <p style={{ color: '#4a6a7a', fontStyle: 'italic' }}>Connecting to cluster control plane...</p>
        )}
      </footer>

      {/* Chaos History Log - Clan Urdnot War Records */}
      <section className="chaos-history-panel">
        <div className="history-header">
          <h3 className="history-title">CLAN URDNOT WAR RECORDS</h3>
          <button className="reset-btn" onClick={handleReset}>RESET TRIALS</button>
        </div>
        <div className="history-list">
          {[...chaosHistory].reverse().map((entry, idx) => {
            let actionDesc = '';
            switch (entry.action) {
              case 'kill_pod':
                actionDesc = `The Rite of Combat was invoked. Warrior ${entry.podName} was culled by the trials.`;
                break;
              case 'starve_cpu':
                actionDesc = 'The Starvation Trial was decreed. Warriors fight under resource siege.';
                break;
              case 'break_health':
                actionDesc = 'The Corrupted Rite was enacted. The health rites have been desecrated.';
                break;
              case 'drain_node':
                actionDesc = 'The Exile Protocol was executed. Warriors driven from their stronghold.';
                break;
              case 'restore':
                actionDesc = 'Blood Rage Suppression enacted. The proving grounds return to order.';
                break;
              default:
                actionDesc = `Action: ${entry.action} executed.`;
            }

            return (
              <div className="history-row" key={`${entry.timestamp}-${idx}`}>
                <span className="history-cycle">CYCLE {entry.timestamp}</span>
                <span className="history-desc">{actionDesc}</span>
                {entry.ediSentence && (
                  <span className="history-edi">— {entry.ediSentence}</span>
                )}
              </div>
            );
          })}
          {chaosHistory.length === 0 && (
            <p style={{ color: '#8a6a4a', fontStyle: 'italic', margin: 0 }}>No records found. The war log is currently empty.</p>
          )}
        </div>
      </section>
    </div>
  );
}
