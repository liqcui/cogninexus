package report

import (
	"context"
	"fmt"
	"html/template"
	"os"
	"time"
)

// HTMLGenerator defines the interface for HTML report generation
type HTMLGenerator interface {
	Generate(ctx context.Context, data *AnalysisResult, outputPath string) error
}

// htmlGenerator is the default HTML generator implementation
type htmlGenerator struct {
	tmpl *template.Template
}

// NewHTMLGenerator creates a new HTML generator
func NewHTMLGenerator() HTMLGenerator {
	return &htmlGenerator{
		tmpl: template.Must(template.New("report").Funcs(templateFuncs()).Parse(htmlTemplate)),
	}
}

// Generate generates an HTML report
func (hg *htmlGenerator) Generate(ctx context.Context, data *AnalysisResult, outputPath string) error {
	// Create output file
	f, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create HTML file: %w", err)
	}
	defer f.Close()

	// Prepare template data
	templateData := map[string]interface{}{
		"Data":        data,
		"GeneratedAt": time.Now().Format("2006-01-02 15:04:05 MST"),
	}

	// Execute template
	if err := hg.tmpl.Execute(f, templateData); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}

// templateFuncs returns custom template functions
func templateFuncs() template.FuncMap {
	return template.FuncMap{
		"formatFloat": func(f float64, precision int) string {
			return fmt.Sprintf("%.*f", precision, f)
		},
		"formatTime": func(t time.Time) string {
			return t.Format("2006-01-02 15:04:05")
		},
		"severityClass": func(severity string) string {
			switch severity {
			case "critical":
				return "severity-critical"
			case "warning":
				return "severity-warning"
			case "info":
				return "severity-info"
			default:
				return ""
			}
		},
		"priorityClass": func(priority string) string {
			switch priority {
			case "high":
				return "priority-high"
			case "medium":
				return "priority-medium"
			case "low":
				return "priority-low"
			default:
				return ""
			}
		},
		"performanceLevelClass": func(level string) string {
			switch level {
			case "excellent":
				return "level-excellent"
			case "good":
				return "level-good"
			case "average":
				return "level-average"
			case "poor":
				return "level-poor"
			default:
				return ""
			}
		},
		"performanceColor": func(level string) string {
			switch level {
			case "excellent":
				return "#00AA00"
			case "good":
				return "#3399FF"
			case "average":
				return "#FF9900"
			case "poor":
				return "#CC0000"
			default:
				return "#000000"
			}
		},
	}
}

// htmlTemplate is the HTML report template
const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>CogniNexus Analysis Report - {{.Data.WorkflowID}}</title>
    <script src="https://cdn.jsdelivr.net/npm/echarts@5.4.3/dist/echarts.min.js"></script>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            line-height: 1.6;
            color: #333;
            background: #f5f5f5;
        }

        .container {
            max-width: 1200px;
            margin: 0 auto;
            padding: 20px;
        }

        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 40px;
            border-radius: 10px;
            margin-bottom: 30px;
            text-align: center;
            box-shadow: 0 4px 6px rgba(0,0,0,0.1);
        }

        .header h1 {
            font-size: 2.5em;
            margin-bottom: 10px;
        }

        .header .subtitle {
            font-size: 1.2em;
            opacity: 0.9;
        }

        .header .workflow-id {
            margin-top: 15px;
            font-size: 0.9em;
            opacity: 0.8;
        }

        .score-badge {
            display: inline-block;
            padding: 20px 40px;
            border-radius: 50px;
            margin: 20px 0;
            font-size: 2em;
            font-weight: bold;
        }

        .level-excellent { background: #00AA00; color: white; }
        .level-good { background: #3399FF; color: white; }
        .level-average { background: #FF9900; color: white; }
        .level-poor { background: #CC0000; color: white; }

        .card {
            background: white;
            border-radius: 10px;
            padding: 30px;
            margin-bottom: 20px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }

        .card h2 {
            color: #667eea;
            margin-bottom: 20px;
            padding-bottom: 10px;
            border-bottom: 2px solid #667eea;
        }

        .summary-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
            gap: 20px;
            margin: 20px 0;
        }

        .summary-item {
            padding: 20px;
            border-radius: 8px;
            background: #f8f9fa;
        }

        .summary-item h3 {
            font-size: 0.9em;
            color: #666;
            margin-bottom: 10px;
        }

        .summary-item .value {
            font-size: 2em;
            font-weight: bold;
            color: #333;
        }

        .issue, .recommendation {
            padding: 15px;
            margin: 15px 0;
            border-radius: 8px;
            border-left: 4px solid;
        }

        .severity-critical {
            background: #ffe6e6;
            border-color: #cc0000;
        }

        .severity-warning {
            background: #fff4e6;
            border-color: #ff9900;
        }

        .severity-info {
            background: #e6f4ff;
            border-color: #3399ff;
        }

        .priority-high {
            background: #ffe6e6;
            border-color: #cc0000;
        }

        .priority-medium {
            background: #fff4e6;
            border-color: #ff9900;
        }

        .priority-low {
            background: #e6f4ff;
            border-color: #3399ff;
        }

        .issue h3, .recommendation h3 {
            font-size: 1.1em;
            margin-bottom: 10px;
        }

        .badge {
            display: inline-block;
            padding: 4px 12px;
            border-radius: 12px;
            font-size: 0.85em;
            font-weight: bold;
            margin-right: 8px;
            text-transform: uppercase;
        }

        .badge-critical { background: #cc0000; color: white; }
        .badge-warning { background: #ff9900; color: white; }
        .badge-info { background: #3399ff; color: white; }
        .badge-high { background: #cc0000; color: white; }
        .badge-medium { background: #ff9900; color: white; }
        .badge-low { background: #3399ff; color: white; }

        .code-example {
            background: #2d2d2d;
            color: #f8f8f2;
            padding: 15px;
            border-radius: 5px;
            overflow-x: auto;
            margin-top: 10px;
            font-family: 'Courier New', monospace;
            font-size: 0.9em;
        }

        .resource-table {
            width: 100%;
            border-collapse: collapse;
            margin: 20px 0;
        }

        .resource-table th,
        .resource-table td {
            padding: 12px;
            text-align: left;
            border-bottom: 1px solid #ddd;
        }

        .resource-table th {
            background: #667eea;
            color: white;
        }

        .resource-table tr:hover {
            background: #f5f5f5;
        }

        .chart-container {
            width: 100%;
            height: 400px;
            margin: 20px 0;
        }

        .footer {
            text-align: center;
            padding: 30px;
            color: #666;
            font-size: 0.9em;
        }

        @media print {
            .container {
                max-width: 100%;
            }
            .card {
                page-break-inside: avoid;
            }
        }
    </style>
</head>
<body>
    <div class="container">
        <!-- Header -->
        <div class="header">
            <h1>CogniNexus Analysis Report</h1>
            <div class="subtitle">
                {{if eq .Data.AnalysisType "training"}}Training Analysis{{else}}Benchmark Analysis{{end}}
            </div>
            <div class="workflow-id">Workflow ID: {{.Data.WorkflowID}}</div>
            {{if .Data.WorkflowName}}
            <div class="workflow-id">Workflow Name: {{.Data.WorkflowName}}</div>
            {{end}}
            <div class="score-badge {{performanceLevelClass .Data.PerformanceLevel}}">
                {{.Data.PerformanceLevel | printf "%s"}} - {{formatFloat .Data.PerformanceScore 1}}/100
            </div>
            <div class="workflow-id">Generated: {{.GeneratedAt}}</div>
        </div>

        <!-- Executive Summary -->
        <div class="card">
            <h2>Executive Summary</h2>
            <div class="summary-grid">
                <div class="summary-item">
                    <h3>Performance Score</h3>
                    <div class="value" style="color: {{performanceColor .Data.PerformanceLevel}}">
                        {{formatFloat .Data.PerformanceScore 1}}/100
                    </div>
                </div>
                <div class="summary-item">
                    <h3>Performance Level</h3>
                    <div class="value">{{.Data.PerformanceLevel}}</div>
                </div>
                <div class="summary-item">
                    <h3>Issues Found</h3>
                    <div class="value">{{.Data.IssueCount}}</div>
                </div>
                <div class="summary-item">
                    <h3>Recommendations</h3>
                    <div class="value">{{len .Data.Recommendations}}</div>
                </div>
            </div>
        </div>

        <!-- Detailed Analysis -->
        <div class="card">
            <h2>Detailed Analysis</h2>
            <p style="line-height: 1.8;">{{.Data.DetailedAnalysis}}</p>
        </div>

        <!-- Resource Usage -->
        {{if .Data.ResourceUsage}}
        <div class="card">
            <h2>Resource Usage</h2>
            <table class="resource-table">
                <thead>
                    <tr>
                        <th>Resource</th>
                        <th>Average</th>
                        <th>Peak</th>
                        <th>Total/Limit</th>
                    </tr>
                </thead>
                <tbody>
                    <tr>
                        <td>GPU Utilization</td>
                        <td>{{formatFloat .Data.ResourceUsage.AverageGPUUtilization 1}}%</td>
                        <td>{{formatFloat .Data.ResourceUsage.PeakGPUUtilization 1}}%</td>
                        <td>-</td>
                    </tr>
                    <tr>
                        <td>GPU Memory</td>
                        <td>{{formatFloat .Data.ResourceUsage.AverageGPUMemoryUsed 1}} GB</td>
                        <td>{{formatFloat .Data.ResourceUsage.PeakGPUMemoryUsed 1}} GB</td>
                        <td>{{formatFloat .Data.ResourceUsage.GPUMemoryTotal 1}} GB</td>
                    </tr>
                    {{if gt .Data.ResourceUsage.AverageCPUUtilization 0.0}}
                    <tr>
                        <td>CPU Utilization</td>
                        <td>{{formatFloat .Data.ResourceUsage.AverageCPUUtilization 1}}%</td>
                        <td>{{formatFloat .Data.ResourceUsage.PeakCPUUtilization 1}}%</td>
                        <td>-</td>
                    </tr>
                    {{end}}
                </tbody>
            </table>

            <!-- GPU Utilization Chart -->
            <div class="chart-container" id="gpu-utilization-chart"></div>
        </div>
        {{end}}

        <!-- Issues -->
        {{if gt (len .Data.Issues) 0}}
        <div class="card">
            <h2>Issues Detected ({{len .Data.Issues}})</h2>
            {{range $index, $issue := .Data.Issues}}
            <div class="issue {{severityClass $issue.Severity}}">
                <h3>
                    <span class="badge badge-{{$issue.Severity}}">{{$issue.Severity}}</span>
                    {{$issue.Category}}
                </h3>
                <p><strong>Description:</strong> {{$issue.Description}}</p>
                {{if $issue.Evidence}}
                <p><strong>Evidence:</strong> {{$issue.Evidence}}</p>
                {{end}}
                {{if $issue.Impact}}
                <p><strong>Impact:</strong> {{$issue.Impact}}</p>
                {{end}}
            </div>
            {{end}}
        </div>
        {{end}}

        <!-- Recommendations -->
        {{if gt (len .Data.Recommendations) 0}}
        <div class="card">
            <h2>Optimization Recommendations ({{len .Data.Recommendations}})</h2>
            {{range $index, $rec := .Data.Recommendations}}
            <div class="recommendation {{priorityClass $rec.Priority}}">
                <h3>
                    <span class="badge badge-{{$rec.Priority}}">{{$rec.Priority}}</span>
                    {{$rec.Title}}
                </h3>
                <p><strong>Description:</strong> {{$rec.Description}}</p>
                {{if $rec.Expected}}
                <p><strong>Expected Result:</strong> {{$rec.Expected}}</p>
                {{end}}
                {{if $rec.CodeExample}}
                <div class="code-example">{{$rec.CodeExample}}</div>
                {{end}}
            </div>
            {{end}}
        </div>
        {{end}}

        <!-- Predictions -->
        {{if .Data.Predictions}}
        <div class="card">
            <h2>Predictions and Recommendations</h2>
            <div class="summary-grid">
                {{if gt .Data.Predictions.EstimatedImprovementPercent 0.0}}
                <div class="summary-item">
                    <h3>Estimated Improvement</h3>
                    <div class="value">{{formatFloat .Data.Predictions.EstimatedImprovementPercent 1}}%</div>
                </div>
                {{end}}
                {{if gt .Data.Predictions.OptimalGPUCount 0}}
                <div class="summary-item">
                    <h3>Optimal GPU Count</h3>
                    <div class="value">{{.Data.Predictions.OptimalGPUCount}}</div>
                </div>
                {{end}}
                {{if gt .Data.Predictions.OptimalBatchSize 0}}
                <div class="summary-item">
                    <h3>Optimal Batch Size</h3>
                    <div class="value">{{.Data.Predictions.OptimalBatchSize}}</div>
                </div>
                {{end}}
                {{if gt .Data.Predictions.EstimatedBestAccuracy 0.0}}
                <div class="summary-item">
                    <h3>Estimated Best Accuracy</h3>
                    <div class="value">{{formatFloat .Data.Predictions.EstimatedBestAccuracy 4}}</div>
                </div>
                {{end}}
            </div>
        </div>
        {{end}}

        <!-- Footer -->
        <div class="footer">
            <p><strong>CogniNexus AI-Powered Analysis Platform</strong></p>
            <p>Generated on {{.GeneratedAt}}</p>
        </div>
    </div>

    {{if .Data.ResourceUsage}}
    <script>
        // GPU Utilization Chart
        var gpuChart = echarts.init(document.getElementById('gpu-utilization-chart'));
        var gpuOption = {
            title: {
                text: 'GPU Resource Utilization',
                left: 'center'
            },
            tooltip: {
                trigger: 'item',
                formatter: '{b}: {c}%'
            },
            legend: {
                orient: 'vertical',
                left: 'left'
            },
            series: [
                {
                    name: 'GPU Utilization',
                    type: 'pie',
                    radius: '50%',
                    data: [
                        {
                            value: {{formatFloat .Data.ResourceUsage.AverageGPUUtilization 1}},
                            name: 'GPU Utilization',
                            itemStyle: {color: '#667eea'}
                        },
                        {
                            value: {{formatFloat (printf "%.1f" (printf "%.1f" .Data.ResourceUsage.AverageGPUUtilization | printf "100 - %s")) 1}},
                            name: 'GPU Idle',
                            itemStyle: {color: '#e0e0e0'}
                        }
                    ],
                    emphasis: {
                        itemStyle: {
                            shadowBlur: 10,
                            shadowOffsetX: 0,
                            shadowColor: 'rgba(0, 0, 0, 0.5)'
                        }
                    }
                }
            ]
        };
        gpuChart.setOption(gpuOption);

        window.addEventListener('resize', function() {
            gpuChart.resize();
        });
    </script>
    {{end}}
</body>
</html>
`
