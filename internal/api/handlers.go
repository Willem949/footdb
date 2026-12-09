package api

import (
	"net/http"
	"strconv"

	"tsdb-go/internal/model"
	"tsdb-go/internal/query"
	"tsdb-go/internal/storage"

	"github.com/gin-gonic/gin"
)

// Handler manages HTTP requests
type Handler struct {
	store    storage.Store
	executor *query.Executor
}

// NewHandler creates a new API handler
func NewHandler(store storage.Store) *Handler {
	return &Handler{
		store:    store,
		executor: query.NewExecutor(store),
	}
}

// CreateSeries handles POST /series
func (h *Handler) CreateSeries(c *gin.Context) {
	var req model.CreateSeriesRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.NewErrorResponse(err, "Invalid request body"))
		return
	}

	if err := req.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, model.NewErrorResponse(err, "Validation failed"))
		return
	}

	if err := h.store.CreateSeries(req.Name, req.ValueType); err != nil {
		c.JSON(http.StatusConflict, model.NewErrorResponse(err, "Failed to create series"))
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Series created successfully",
		"series":  req.Name,
	})
}

// InsertPoints handles POST /points
func (h *Handler) InsertPoints(c *gin.Context) {
	var req model.InsertPointsRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.NewErrorResponse(err, "Invalid request body"))
		return
	}

	if err := req.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, model.NewErrorResponse(err, "Validation failed"))
		return
	}

	if err := h.store.InsertPoints(req.SeriesName, req.Points); err != nil {
		c.JSON(http.StatusNotFound, model.NewErrorResponse(err, "Failed to insert points"))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "Points inserted successfully",
		"series":       req.SeriesName,
		"points_count": len(req.Points),
	})
}

// GetSeriesRange handles GET /series/:name?from=&to=
func (h *Handler) GetSeriesRange(c *gin.Context) {
	seriesName := c.Param("name")

	fromStr := c.Query("from")
	toStr := c.Query("to")

	if fromStr == "" || toStr == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error:   "missing_parameters",
			Message: "Both 'from' and 'to' query parameters are required",
		})
		return
	}

	from, err := strconv.ParseInt(fromStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error:   "invalid_from",
			Message: "Parameter 'from' must be a valid integer",
		})
		return
	}

	to, err := strconv.ParseInt(toStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error:   "invalid_to",
			Message: "Parameter 'to' must be a valid integer",
		})
		return
	}

	points, valueType, err := h.store.SelectRange(seriesName, from, to)
	if err != nil {
		c.JSON(http.StatusNotFound, model.NewErrorResponse(err, "Failed to retrieve data"))
		return
	}

	typedPoints, err := model.ToTypedPoints(points, valueType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.NewErrorResponse(err, "Failed to serialize data"))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"series": seriesName,
		"from":   from,
		"to":     to,
		"count":  len(typedPoints),
		"points": typedPoints,
	})
}

// ExecuteQuery handles POST /query
func (h *Handler) ExecuteQuery(c *gin.Context) {
	var req model.QueryRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.NewErrorResponse(err, "Invalid request body"))
		return
	}

	if req.SQL == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error:   "empty_query",
			Message: "SQL query cannot be empty",
		})
		return
	}

	result, err := h.executor.ExecuteQuery(req.SQL)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.NewErrorResponse(err, "Query execution failed"))
		return
	}

	c.JSON(http.StatusOK, result)
}

// ListSeries handles GET /series
func (h *Handler) ListSeries(c *gin.Context) {
	series := h.store.ListSeries()
	c.JSON(http.StatusOK, gin.H{
		"count":  len(series),
		"series": series,
	})
}

// GetHealth handles GET /health
func (h *Handler) GetHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":       "healthy",
		"series_count": h.store.Count(),
		"points_count": h.store.PointCount(),
	})
}

// GetDashboard serves an ultra modern and stylish HTML dashboard
func (h *Handler) GetDashboard(c *gin.Context) {
	html := `<!DOCTYPE html>
<html lang="fr">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>FootDB - Pro Dashboard</title>
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Inter:wght@300;400;500;600;700;800&display=swap" rel="stylesheet">
    <script src="https://cdn.jsdelivr.net/npm/chart.js@4.4.0/dist/chart.umd.min.js"></script>
    <style>
        :root {
            --primary: #6366f1;
            --primary-dark: #4f46e5;
            --secondary: #8b5cf6;
            --success: #10b981;
            --danger: #ef4444;
            --warning: #f59e0b;
            --dark: #0f172a;
            --dark-light: #1e293b;
            --gray: #64748b;
            --gray-light: #94a3b8;
            --bg: #0a0f1e;
            --card-bg: #151b2e;
            --border: #1e293b;
            --text: #f1f5f9;
            --text-dim: #94a3b8;
        }

        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        body {
            font-family: 'Inter', -apple-system, BlinkMacSystemFont, sans-serif;
            background: var(--bg);
            color: var(--text);
            min-height: 100vh;
            line-height: 1.6;
            overflow-x: hidden;
        }

        /* Animated Background */
        body::before {
            content: '';
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background:
                radial-gradient(circle at 20% 50%, rgba(99, 102, 241, 0.15) 0%, transparent 50%),
                radial-gradient(circle at 80% 80%, rgba(139, 92, 246, 0.15) 0%, transparent 50%),
                radial-gradient(circle at 40% 90%, rgba(16, 185, 129, 0.1) 0%, transparent 50%);
            z-index: -1;
            animation: float 20s ease-in-out infinite;
        }

        @keyframes float {
            0%, 100% { transform: translate(0, 0); }
            33% { transform: translate(30px, -30px); }
            66% { transform: translate(-20px, 20px); }
        }

        /* Navigation */
        nav {
            background: rgba(21, 27, 46, 0.8);
            backdrop-filter: blur(20px);
            border-bottom: 1px solid var(--border);
            padding: 1rem 2rem;
            position: sticky;
            top: 0;
            z-index: 100;
            box-shadow: 0 4px 24px rgba(0, 0, 0, 0.3);
        }

        .nav-content {
            max-width: 1400px;
            margin: 0 auto;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }

        .logo {
            font-size: 1.8rem;
            font-weight: 800;
            background: linear-gradient(135deg, var(--primary) 0%, var(--secondary) 100%);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            background-clip: text;
            display: flex;
            align-items: center;
            gap: 0.5rem;
        }

        .status-badge {
            display: flex;
            align-items: center;
            gap: 0.5rem;
            padding: 0.5rem 1rem;
            background: rgba(16, 185, 129, 0.1);
            border: 1px solid rgba(16, 185, 129, 0.3);
            border-radius: 50px;
            color: var(--success);
            font-size: 0.875rem;
            font-weight: 600;
        }

        .status-dot {
            width: 8px;
            height: 8px;
            background: var(--success);
            border-radius: 50%;
            animation: pulse 2s ease-in-out infinite;
        }

        @keyframes pulse {
            0%, 100% { opacity: 1; transform: scale(1); }
            50% { opacity: 0.5; transform: scale(1.2); }
        }

        /* Container */
        .container {
            max-width: 1400px;
            margin: 0 auto;
            padding: 2rem;
        }

        /* Hero Section */
        .hero {
            text-align: center;
            padding: 3rem 0;
            margin-bottom: 2rem;
        }

        .hero h1 {
            font-size: 3.5rem;
            font-weight: 800;
            background: linear-gradient(135deg, var(--primary) 0%, var(--secondary) 50%, var(--success) 100%);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            background-clip: text;
            margin-bottom: 1rem;
            letter-spacing: -0.02em;
        }

        .hero p {
            font-size: 1.25rem;
            color: var(--text-dim);
            font-weight: 400;
        }

        /* Stats Cards */
        .stats-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
            gap: 1.5rem;
            margin-bottom: 2rem;
        }

        .stat-card {
            background: var(--card-bg);
            border: 1px solid var(--border);
            border-radius: 1rem;
            padding: 1.5rem;
            position: relative;
            overflow: hidden;
            transition: all 0.3s ease, transform 0.2s ease;
        }

        .stat-card::before {
            content: '';
            position: absolute;
            top: 0;
            left: 0;
            width: 100%;
            height: 4px;
            background: linear-gradient(90deg, var(--primary), var(--secondary));
        }

        .stat-card:hover {
            transform: translateY(-4px);
            border-color: var(--primary);
            box-shadow: 0 20px 40px rgba(99, 102, 241, 0.2);
        }

        .stat-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 1rem;
        }

        .stat-icon {
            width: 48px;
            height: 48px;
            border-radius: 12px;
            display: flex;
            align-items: center;
            justify-content: center;
            font-size: 1.5rem;
            background: linear-gradient(135deg, rgba(99, 102, 241, 0.2), rgba(139, 92, 246, 0.2));
        }

        .stat-value {
            font-size: 2.5rem;
            font-weight: 800;
            color: var(--text);
            line-height: 1;
            margin-bottom: 0.5rem;
        }

        .stat-label {
            color: var(--text-dim);
            font-size: 0.875rem;
            font-weight: 500;
            text-transform: uppercase;
            letter-spacing: 0.05em;
        }

        /* Section Cards */
        .section-card {
            background: var(--card-bg);
            border: 1px solid var(--border);
            border-radius: 1rem;
            padding: 2rem;
            margin-bottom: 1.5rem;
            transition: all 0.3s ease;
        }

        .section-card:hover {
            border-color: rgba(99, 102, 241, 0.5);
            box-shadow: 0 8px 32px rgba(0, 0, 0, 0.3);
        }

        .section-header {
            display: flex;
            align-items: center;
            gap: 1rem;
            margin-bottom: 1.5rem;
            padding-bottom: 1rem;
            border-bottom: 1px solid var(--border);
        }

        .section-icon {
            width: 40px;
            height: 40px;
            border-radius: 10px;
            display: flex;
            align-items: center;
            justify-content: center;
            font-size: 1.25rem;
            background: linear-gradient(135deg, var(--primary), var(--secondary));
        }

        .section-title {
            font-size: 1.5rem;
            font-weight: 700;
            color: var(--text);
        }

        /* Form Elements */
        .form-grid {
            display: grid;
            gap: 1.5rem;
        }

        .form-group {
            display: flex;
            flex-direction: column;
            gap: 0.5rem;
        }

        label {
            font-size: 0.875rem;
            font-weight: 600;
            color: var(--text);
            text-transform: uppercase;
            letter-spacing: 0.05em;
        }

        input, textarea, select {
            width: 100%;
            padding: 0.875rem 1rem;
            background: rgba(15, 23, 42, 0.5);
            border: 1px solid var(--border);
            border-radius: 0.5rem;
            color: var(--text);
            font-size: 0.95rem;
            font-family: 'Inter', monospace;
            transition: all 0.3s ease;
        }

        input:focus, textarea:focus, select:focus {
            outline: none;
            border-color: var(--primary);
            background: rgba(15, 23, 42, 0.8);
            box-shadow: 0 0 0 3px rgba(99, 102, 241, 0.1);
        }

        textarea {
            resize: vertical;
            font-family: 'Monaco', 'Courier New', monospace;
            line-height: 1.5;
        }

        /* Buttons */
        .btn {
            padding: 0.875rem 1.75rem;
            border: none;
            border-radius: 0.5rem;
            font-size: 0.95rem;
            font-weight: 600;
            cursor: pointer;
            transition: all 0.3s ease;
            display: inline-flex;
            align-items: center;
            gap: 0.5rem;
            text-transform: uppercase;
            letter-spacing: 0.05em;
        }

        .btn-primary {
            background: linear-gradient(135deg, var(--primary), var(--secondary));
            color: white;
            box-shadow: 0 4px 16px rgba(99, 102, 241, 0.3);
        }

        .btn-primary:hover {
            transform: translateY(-2px);
            box-shadow: 0 8px 24px rgba(99, 102, 241, 0.4);
        }

        .btn-primary:active {
            transform: translateY(0);
        }

        .btn-secondary {
            background: var(--card-bg);
            color: var(--text);
            border: 1px solid var(--border);
        }

        .btn-secondary:hover {
            border-color: var(--primary);
            background: rgba(99, 102, 241, 0.1);
        }

        /* Results */
        .result-box {
            margin-top: 1rem;
            padding: 1rem;
            background: rgba(15, 23, 42, 0.8);
            border: 1px solid var(--border);
            border-left: 4px solid var(--primary);
            border-radius: 0.5rem;
            animation: slideIn 0.3s ease;
        }

        @keyframes slideIn {
            from {
                opacity: 0;
                transform: translateY(-10px);
            }
            to {
                opacity: 1;
                transform: translateY(0);
            }
        }

        pre {
            background: #0d1117;
            color: #c9d1d9;
            padding: 1rem;
            border-radius: 0.5rem;
            overflow-x: auto;
            font-size: 0.875rem;
            font-family: 'Monaco', 'Courier New', monospace;
            line-height: 1.6;
            border: 1px solid #30363d;
        }

        /* Series Tags */
        .series-grid {
            display: flex;
            flex-wrap: wrap;
            gap: 0.75rem;
        }

        .series-tag {
            padding: 0.5rem 1rem;
            background: linear-gradient(135deg, rgba(99, 102, 241, 0.2), rgba(139, 92, 246, 0.2));
            border: 1px solid rgba(99, 102, 241, 0.3);
            border-radius: 50px;
            color: var(--text);
            font-size: 0.875rem;
            font-weight: 600;
            display: inline-flex;
            align-items: center;
            gap: 0.5rem;
            transition: all 0.3s ease;
        }

        .series-tag:hover {
            transform: scale(1.05);
            border-color: var(--primary);
            background: linear-gradient(135deg, rgba(99, 102, 241, 0.3), rgba(139, 92, 246, 0.3));
        }

        .series-tag::before {
            content: '📊';
        }

        .empty-state {
            text-align: center;
            padding: 3rem;
            color: var(--text-dim);
        }

        .empty-state-icon {
            font-size: 4rem;
            margin-bottom: 1rem;
            opacity: 0.5;
        }

        /* Loading Spinner */
        .spinner {
            display: inline-block;
            width: 16px;
            height: 16px;
            border: 2px solid rgba(255, 255, 255, 0.3);
            border-top-color: white;
            border-radius: 50%;
            animation: spin 0.8s linear infinite;
        }

        @keyframes spin {
            to { transform: rotate(360deg); }
        }

        /* Responsive */
        @media (max-width: 768px) {
            .hero h1 { font-size: 2rem; }
            .hero p { font-size: 1rem; }
            .stats-grid { grid-template-columns: 1fr; }
            nav { padding: 1rem; }
            .container { padding: 1rem; }
        }

        /* Scrollbar */
        ::-webkit-scrollbar {
            width: 8px;
            height: 8px;
        }

        ::-webkit-scrollbar-track {
            background: var(--dark);
        }

        ::-webkit-scrollbar-thumb {
            background: var(--border);
            border-radius: 4px;
        }

        ::-webkit-scrollbar-thumb:hover {
            background: var(--gray);
        }
    </style>
</head>
<body>
    <nav>
        <div class="nav-content">
            <div class="logo"><span>⚽</span> FootDB</div>
            <div class="status-badge">
                <span class="status-dot"></span>
                <span>System Online</span>
            </div>
        </div>
    </nav>

    <div class="container">
        <div class="hero">
            <h1>Time Series Database</h1>
            <p>Real-time football statistics tracking platform</p>
        </div>

        <div class="stats-grid">
            <div class="stat-card">
                <div class="stat-header">
                    <div class="stat-icon">📊</div>
                </div>
                <div class="stat-value" id="seriesCount">0</div>
                <div class="stat-label">Total Series</div>
            </div>
            <div class="stat-card">
                <div class="stat-header">
                    <div class="stat-icon">📈</div>
                </div>
                <div class="stat-value" id="pointsCount">0</div>
                <div class="stat-label">Data Points</div>
            </div>
            <div class="stat-card">
                <div class="stat-header">
                    <div class="stat-icon">⚡</div>
                </div>
                <div class="stat-value" id="uptimeDisplay">100%</div>
                <div class="stat-label">Uptime</div>
            </div>
        </div>

        <div class="section-card">
            <div class="section-header">
                <div class="section-icon">📚</div>
                <div class="section-title">Available Series</div>
            </div>
            <div id="seriesList" class="series-grid"></div>
            <button class="btn btn-secondary" onclick="loadSeries()" style="margin-top: 1rem;">
                <span>🔄</span> Refresh
            </button>
        </div>

        <div class="section-card">
            <div class="section-header">
                <div class="section-icon">➕</div>
                <div class="section-title">Create New Series</div>
            </div>
            <div class="form-grid">
                <div class="form-group">
                    <label>Series Name</label>
                    <input type="text" id="seriesName" placeholder="match1.PSG.mbappe.speed_kmh">
                </div>
                <div class="form-group">
                    <label>Value Type</label>
                    <select id="valueType">
                        <option value="float64">Float 64</option>
                        <option value="float32">Float 32</option>
                        <option value="int64">Integer 64</option>
                        <option value="int32">Integer 32</option>
                    </select>
                </div>
            </div>
            <button class="btn btn-primary" onclick="createSeries()" style="margin-top: 1rem;">
                <span>✨</span> Create Series
            </button>
            <div id="createResult" style="display:none;"></div>
        </div>

        <div class="section-card">
            <div class="section-header">
                <div class="section-icon">📝</div>
                <div class="section-title">Insert Data Points</div>
            </div>
            <div class="form-grid">
                <div class="form-group">
                    <label>Series Name</label>
                    <input type="text" id="insertSeriesName" placeholder="match1.PSG.mbappe.speed_kmh">
                </div>
                <div class="form-group">
                    <label>JSON Data Points</label>
                    <textarea id="points" rows="5">[{"ts": 0, "value": 28.5}, {"ts": 1, "value": 30.2}, {"ts": 2, "value": 29.8}]</textarea>
                </div>
            </div>
            <button class="btn btn-primary" onclick="insertPoints()" style="margin-top: 1rem;">
                <span>💾</span> Insert Points
            </button>
            <div id="insertResult" style="display:none;"></div>
        </div>

        <div class="section-card">
            <div class="section-header">
                <div class="section-icon">🗑️</div>
                <div class="section-title">Delete Series</div>
            </div>
            <div class="form-group">
                <label>Series to Drop</label>
                <select id="deleteSeriesSelect">
                    <option value="">-- Select a series to delete --</option>
                </select>
            </div>
            <button class="btn btn-danger" onclick="deleteSeries()" style="margin-top: 1rem; background: linear-gradient(135deg, var(--danger), #c0262e);">
                <span>🗑️</span> Delete Series
            </button>
            <div id="deleteSeriesResult" style="display:none;"></div>
        </div>

        <div class="section-card">
            <div class="section-header">
                <div class="section-icon">🧹</div>
                <div class="section-title">Delete Points</div>
            </div>
            <div class="form-group">
                <label>Series</label>
                <select id="deletePointsSeries">
                    <option value="">-- Select a series --</option>
                </select>
            </div>
            <div class="form-group" style="display: grid; grid-template-columns: 1fr 1fr; gap: 1rem;">
                <div>
                    <label>From Timestamp</label>
                    <input type="number" id="deleteFrom" value="0" placeholder="0">
                </div>
                <div>
                    <label>To Timestamp</label>
                    <input type="number" id="deleteTo" value="100" placeholder="100">
                </div>
            </div>
            <button class="btn btn-danger" onclick="deletePoints()" style="margin-top: 1rem; background: linear-gradient(135deg, var(--danger), #c0262e);">
                <span>🧹</span> Delete Points
            </button>
            <div id="deletePointsResult" style="display:none;"></div>
        </div>

        <div class="section-card">
            <div class="section-header">
                <div class="section-icon">🔍</div>
                <div class="section-title">SQL Query</div>
            </div>
            <div class="form-group">
                <label>SQL Statement</label>
                <textarea id="sqlQuery" rows="3">SELECT * FROM match1.PSG.mbappe.speed_kmh WHERE time BETWEEN 0 AND 10</textarea>
            </div>
            <button class="btn btn-primary" onclick="executeQuery()" style="margin-top: 1rem;">
                <span>▶️</span> Execute Query
            </button>
            <div id="queryResult" style="display:none;"></div>
        </div>

        <div class="section-card">
            <div class="section-header">
                <div class="section-icon">📈</div>
                <div class="section-title">Data Visualization</div>
            </div>
            <div class="form-grid">
                <div class="form-group">
                    <label>Select Series to Visualize</label>
                    <select id="vizSeriesName" style="background: rgba(15, 23, 42, 0.5); color: var(--text);">
                        <option value="">-- Select a series --</option>
                    </select>
                </div>
                <div class="form-group" style="display: grid; grid-template-columns: 1fr 1fr; gap: 1rem;">
                    <div>
                        <label>From Timestamp</label>
                        <input type="number" id="vizFrom" value="0" placeholder="0">
                    </div>
                    <div>
                        <label>To Timestamp</label>
                        <input type="number" id="vizTo" value="100" placeholder="100">
                    </div>
                </div>
            </div>
            <button class="btn btn-primary" onclick="visualizeSeries()" style="margin-top: 1rem;">
                <span>📊</span> Visualize
            </button>
            <div id="chartContainer" style="display:none; margin-top: 2rem;">
                <canvas id="timeSeriesChart"></canvas>
            </div>
        </div>
    </div>

    <script>
        const API_BASE = '';
        let updateInterval;
        let chart = null;

        async function loadHealth() {
            try {
                const res = await fetch(API_BASE + '/health');
                const data = await res.json();

                // Get current values
                const currentSeries = parseInt(document.getElementById('seriesCount').textContent) || 0;
                const currentPoints = parseInt(document.getElementById('pointsCount').textContent) || 0;

                // Animate to new values
                animateValue('seriesCount', currentSeries, data.series_count, 500);
                animateValue('pointsCount', currentPoints, data.points_count, 500);

                // Add pulse effect if values changed
                if (currentSeries !== data.series_count) {
                    pulseElement('seriesCount');
                }
                if (currentPoints !== data.points_count) {
                    pulseElement('pointsCount');
                }
            } catch (err) {
                console.error('Error loading health:', err);
            }
        }

        function pulseElement(id) {
            const el = document.getElementById(id).parentElement;
            el.style.transform = 'scale(1.1)';
            setTimeout(() => {
                el.style.transform = 'scale(1)';
            }, 200);
        }

        function animateValue(id, start, end, duration) {
            const el = document.getElementById(id);
            const range = end - start;
            const increment = range / (duration / 16);
            let current = start;

            const timer = setInterval(() => {
                current += increment;
                if ((increment > 0 && current >= end) || (increment < 0 && current <= end)) {
                    current = end;
                    clearInterval(timer);
                }
                el.textContent = Math.round(current);
            }, 16);
        }

        async function loadSeries() {
            try {
                const res = await fetch(API_BASE + '/series');
                const data = await res.json();
                const list = document.getElementById('seriesList');

                if (data.series && data.series.length > 0) {
                    list.innerHTML = data.series.map(s =>
                        '<span class="series-tag">' + s + '</span>'
                    ).join('');

                    // Update visualization and deletion dropdowns
                    const vizSelect = document.getElementById('vizSeriesName');
                    const deleteSelect = document.getElementById('deleteSeriesSelect');
                    const deletePointsSelect = document.getElementById('deletePointsSeries');

                    const options = '<option value="">-- Select a series --</option>' + data.series.map(s => '<option value="' + s + '">' + s + '</option>').join('');
                    vizSelect.innerHTML = options;
                    deleteSelect.innerHTML = options;
                    deletePointsSelect.innerHTML = options;
                } else {
                    list.innerHTML = '<div class="empty-state"><div class="empty-state-icon">📭</div><p>No series available yet. Create your first one!</p></div>';
                }
                loadHealth();
            } catch (err) {
                console.error('Error loading series:', err);
            }
        }

        async function deleteSeries() {
            const series = document.getElementById('deleteSeriesSelect').value;
            const resultDiv = document.getElementById('deleteSeriesResult');

            if (!series) {
                alert('Please select a series to delete');
                return;
            }

            if (!confirm('Are you sure you want to DROP TABLE "' + series + '"? This will delete the entire series.')) return;

            const sql = 'DROP TABLE ' + series;
            try {
                const res = await fetch(API_BASE + '/query', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({sql})
                });
                const data = await res.json();
                showResult(resultDiv, data, res.ok);
                if (res.ok) {
                    loadSeries();
                    loadHealth();
                }
            } catch (err) {
                showResult(resultDiv, {error: err.message}, false);
            }
        }

        async function deletePoints() {
            const series = document.getElementById('deletePointsSeries').value;
            const from = parseInt(document.getElementById('deleteFrom').value) || 0;
            const to = parseInt(document.getElementById('deleteTo').value) || 0;
            const resultDiv = document.getElementById('deletePointsResult');

            if (!series) {
                alert('Please select a series to delete points from');
                return;
            }
            if (from > to) {
                alert('From must be less than or equal to To');
                return;
            }

            if (!confirm('Delete points in ' + series + ' from ' + from + ' to ' + to + '?')) return;

            const sql = 'DELETE FROM ' + series + ' WHERE time BETWEEN ' + from + ' AND ' + to;
            try {
                const res = await fetch(API_BASE + '/query', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({sql})
                });
                const data = await res.json();
                showResult(resultDiv, data, res.ok);
                if (res.ok) {
                    loadSeries();
                    loadHealth();
                }
            } catch (err) {
                showResult(resultDiv, {error: err.message}, false);
            }
        }

        async function createSeries() {
            const name = document.getElementById('seriesName').value;
            const valueType = document.getElementById('valueType').value;
            const resultDiv = document.getElementById('createResult');

            if (!name) {
                showResult(resultDiv, {error: 'Series name is required'}, false);
                return;
            }

            try {
                const res = await fetch(API_BASE + '/series', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({name, value_type: valueType})
                });
                const data = await res.json();
                showResult(resultDiv, data, res.ok);
                if (res.ok) {
                    document.getElementById('seriesName').value = '';
                    loadSeries();
                    loadHealth(); // Update counters immediately
                }
            } catch (err) {
                showResult(resultDiv, {error: err.message}, false);
            }
        }

        async function insertPoints() {
            const seriesName = document.getElementById('insertSeriesName').value;
            const pointsText = document.getElementById('points').value;
            const resultDiv = document.getElementById('insertResult');

            if (!seriesName) {
                showResult(resultDiv, {error: 'Series name is required'}, false);
                return;
            }

            try {
                const points = JSON.parse(pointsText);
                const res = await fetch(API_BASE + '/points', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({series: seriesName, points})
                });
                const data = await res.json();
                showResult(resultDiv, data, res.ok);
                if (res.ok) {
                    loadHealth(); // Update counters immediately
                }
            } catch (err) {
                showResult(resultDiv, {error: err.message}, false);
            }
        }

        async function executeQuery() {
            const sql = document.getElementById('sqlQuery').value;
            const resultDiv = document.getElementById('queryResult');

            if (!sql) {
                showResult(resultDiv, {error: 'SQL query is required'}, false);
                return;
            }

            try {
                const res = await fetch(API_BASE + '/query', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({sql})
                });
                const data = await res.json();
                showResult(resultDiv, data, res.ok);
            } catch (err) {
                showResult(resultDiv, {error: err.message}, false);
            }
        }

        function showResult(div, data, success) {
            div.style.display = 'block';
            div.className = 'result-box';
            div.style.borderLeftColor = success ? 'var(--success)' : 'var(--danger)';
            div.innerHTML = '<pre>' + JSON.stringify(data, null, 2) + '</pre>';
        }

        async function visualizeSeries() {
            const seriesName = document.getElementById('vizSeriesName').value;
            const from = parseInt(document.getElementById('vizFrom').value) || 0;
            const to = parseInt(document.getElementById('vizTo').value) || 100;
            const chartContainer = document.getElementById('chartContainer');

            if (!seriesName) {
                alert('Please select a series to visualize');
                return;
            }

            try {
                // Fetch data
                const res = await fetch(API_BASE + '/series/' + encodeURIComponent(seriesName) + '?from=' + from + '&to=' + to);
                const data = await res.json();

                if (!res.ok || !data.points || data.points.length === 0) {
                    alert('No data found for the selected range');
                    return;
                }

                // Prepare chart data
                const labels = data.points.map(p => p.ts);
                const values = data.points.map(p => p.value);

                // Show container
                chartContainer.style.display = 'block';

                // Destroy existing chart
                if (chart) {
                    chart.destroy();
                }

                // Create new chart
                const ctx = document.getElementById('timeSeriesChart').getContext('2d');
                chart = new Chart(ctx, {
                    type: 'line',
                    data: {
                        labels: labels,
                        datasets: [{
                            label: seriesName,
                            data: values,
                            borderColor: 'rgb(99, 102, 241)',
                            backgroundColor: 'rgba(99, 102, 241, 0.1)',
                            borderWidth: 2,
                            fill: true,
                            tension: 0.4,
                            pointRadius: 4,
                            pointBackgroundColor: 'rgb(99, 102, 241)',
                            pointBorderColor: '#fff',
                            pointBorderWidth: 2,
                            pointHoverRadius: 6
                        }]
                    },
                    options: {
                        responsive: true,
                        maintainAspectRatio: true,
                        plugins: {
                            legend: {
                                display: true,
                                labels: {
                                    color: 'rgb(241, 245, 249)',
                                    font: {
                                        size: 14,
                                        family: 'Inter'
                                    }
                                }
                            },
                            title: {
                                display: true,
                                text: 'Time Series: ' + seriesName,
                                color: 'rgb(241, 245, 249)',
                                font: {
                                    size: 18,
                                    family: 'Inter',
                                    weight: 'bold'
                                }
                            },
                            tooltip: {
                                backgroundColor: 'rgba(21, 27, 46, 0.9)',
                                titleColor: 'rgb(241, 245, 249)',
                                bodyColor: 'rgb(241, 245, 249)',
                                borderColor: 'rgb(99, 102, 241)',
                                borderWidth: 1,
                                padding: 12,
                                displayColors: true,
                                callbacks: {
                                    title: function(context) {
                                        return 'Timestamp: ' + context[0].label;
                                    },
                                    label: function(context) {
                                        return 'Value: ' + context.parsed.y.toFixed(2);
                                    }
                                }
                            }
                        },
                        scales: {
                            x: {
                                title: {
                                    display: true,
                                    text: 'Timestamp',
                                    color: 'rgb(148, 163, 184)',
                                    font: {
                                        size: 14,
                                        family: 'Inter',
                                        weight: '600'
                                    }
                                },
                                ticks: {
                                    color: 'rgb(148, 163, 184)',
                                    font: {
                                        size: 12
                                    }
                                },
                                grid: {
                                    color: 'rgba(30, 41, 59, 0.5)',
                                    drawBorder: false
                                }
                            },
                            y: {
                                title: {
                                    display: true,
                                    text: 'Value',
                                    color: 'rgb(148, 163, 184)',
                                    font: {
                                        size: 14,
                                        family: 'Inter',
                                        weight: '600'
                                    }
                                },
                                ticks: {
                                    color: 'rgb(148, 163, 184)',
                                    font: {
                                        size: 12
                                    }
                                },
                                grid: {
                                    color: 'rgba(30, 41, 59, 0.5)',
                                    drawBorder: false
                                }
                            }
                        },
                        interaction: {
                            intersect: false,
                            mode: 'index'
                        }
                    }
                });

            } catch (err) {
                alert('Error visualizing data: ' + err.message);
                console.error('Visualization error:', err);
            }
        }

        // Initialize
        loadHealth();
        loadSeries();
        updateInterval = setInterval(loadHealth, 5000);
    </script>
</body>
</html>`
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}
