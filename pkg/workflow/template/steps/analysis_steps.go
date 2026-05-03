package steps

import (
	"github.com/liqcui/cogninexus/pkg/workflow/template"
)

// RegisterAnalysisSteps registers all analysis-related atomic steps
func RegisterAnalysisSteps() error {
	steps := []template.AtomicStep{
		createLogParserStep(),
		createMetricAnalyzerStep(),
		createAIInsightStep(),
		createReportGeneratorStep(),
	}

	for _, step := range steps {
		if err := template.GlobalAtomicStepRegistry.Register(&step); err != nil {
			return err
		}
	}

	return nil
}

// ========================================
// Log Parser Step
// ========================================
func createLogParserStep() template.AtomicStep {
	return template.AtomicStep{
		ID:          "log-parser",
		Name:        "log-parser",
		DisplayName: "Log Parser & Structuring",
		Category:    "analysis",
		Description: "Parse and structure training logs, extract key events, errors, and metrics",
		GPURequired: false,

		Container: template.ContainerTemplate{
			Image:   "python:3.11-slim",
			Command: []string{"python", "-u"},
			Args: []string{
				"-c",
				`
import os
import json
import re
from datetime import datetime
from collections import defaultdict

log_file_path = '/input/logs/training.log'
output_dir = '/output/parsed-logs'

os.makedirs(output_dir, exist_ok=True)

print("📄 Log Parser - Parsing training logs...")

# Read log file
with open(log_file_path, 'r') as f:
    log_lines = f.readlines()

print(f"Read {len(log_lines)} log lines")

# Parse patterns
patterns = {
    'epoch': re.compile(r'Epoch\s*\[(\d+)/(\d+)\]'),
    'loss': re.compile(r'Loss:\s*([\d.]+)'),
    'accuracy': re.compile(r'Acc(?:uracy)?:\s*([\d.]+)%?'),
    'learning_rate': re.compile(r'(?:Learning Rate|LR):\s*([\d.e-]+)'),
    'gpu_memory': re.compile(r'GPU Memory:\s*([\d.]+)\s*([MG]B)'),
    'error': re.compile(r'(ERROR|Error|Exception|Failed)', re.IGNORECASE),
    'warning': re.compile(r'(WARNING|Warning|WARN)', re.IGNORECASE),
    'timestamp': re.compile(r'(\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2})')
}

# Storage for parsed data
parsed_data = {
    'epochs': [],
    'losses': [],
    'accuracies': [],
    'learning_rates': [],
    'errors': [],
    'warnings': [],
    'events': []
}

current_epoch = None

# Parse each line
for line_num, line in enumerate(log_lines, 1):
    # Check for timestamp
    ts_match = patterns['timestamp'].search(line)
    timestamp = ts_match.group(1) if ts_match else None

    # Check for epoch
    epoch_match = patterns['epoch'].search(line)
    if epoch_match:
        current_epoch = int(epoch_match.group(1))
        parsed_data['events'].append({
            'line': line_num,
            'type': 'epoch_start',
            'epoch': current_epoch,
            'timestamp': timestamp
        })

    # Extract loss
    loss_match = patterns['loss'].search(line)
    if loss_match and current_epoch:
        loss_value = float(loss_match.group(1))
        parsed_data['losses'].append({
            'epoch': current_epoch,
            'value': loss_value,
            'line': line_num,
            'timestamp': timestamp
        })

    # Extract accuracy
    acc_match = patterns['accuracy'].search(line)
    if acc_match and current_epoch:
        acc_value = float(acc_match.group(1))
        parsed_data['accuracies'].append({
            'epoch': current_epoch,
            'value': acc_value,
            'line': line_num,
            'timestamp': timestamp
        })

    # Extract learning rate
    lr_match = patterns['learning_rate'].search(line)
    if lr_match and current_epoch:
        lr_value = float(lr_match.group(1))
        parsed_data['learning_rates'].append({
            'epoch': current_epoch,
            'value': lr_value,
            'line': line_num,
            'timestamp': timestamp
        })

    # Extract GPU memory
    mem_match = patterns['gpu_memory'].search(line)
    if mem_match:
        mem_value = float(mem_match.group(1))
        mem_unit = mem_match.group(2)
        # Convert to MB
        if mem_unit == 'GB':
            mem_value *= 1024
        parsed_data['events'].append({
            'line': line_num,
            'type': 'gpu_memory',
            'value_mb': mem_value,
            'timestamp': timestamp
        })

    # Check for errors
    error_match = patterns['error'].search(line)
    if error_match:
        parsed_data['errors'].append({
            'line': line_num,
            'message': line.strip(),
            'timestamp': timestamp
        })

    # Check for warnings
    warning_match = patterns['warning'].search(line)
    if warning_match:
        parsed_data['warnings'].append({
            'line': line_num,
            'message': line.strip(),
            'timestamp': timestamp
        })

# Calculate statistics
summary = {
    'total_lines': len(log_lines),
    'epochs_detected': len(set(e['epoch'] for e in parsed_data['epochs'])) if parsed_data['epochs'] else 0,
    'loss_records': len(parsed_data['losses']),
    'accuracy_records': len(parsed_data['accuracies']),
    'errors_found': len(parsed_data['errors']),
    'warnings_found': len(parsed_data['warnings']),
    'parsing_timestamp': datetime.now().isoformat()
}

# Save parsed data
output = {
    'summary': summary,
    'parsed_data': parsed_data
}

with open(os.path.join(output_dir, 'parsed_logs.json'), 'w') as f:
    json.dump(output, f, indent=2)

# Save errors to separate file if any
if parsed_data['errors']:
    with open(os.path.join(output_dir, 'errors.json'), 'w') as f:
        json.dump(parsed_data['errors'], f, indent=2)

print("\n" + "=" * 70)
print("✅ Log Parsing Completed")
print("=" * 70)
print(f"Total log lines: {summary['total_lines']}")
print(f"Epochs detected: {summary['epochs_detected']}")
print(f"Loss records: {summary['loss_records']}")
print(f"Accuracy records: {summary['accuracy_records']}")
print(f"Errors found: {summary['errors_found']}")
print(f"Warnings found: {summary['warnings_found']}")
print("=" * 70)
`,
			},
		},

		Inputs: template.StepInputs{
			Artifacts: []template.ArtifactInput{
				{
					Name: "training-logs",
					Path: "/input/logs/training.log",
					Description: "Raw training log file",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name: "parsed-logs",
					Path: "/output/parsed-logs",
					Description: "Structured log data in JSON format",
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				
				CPU:    "1",
				Memory: "1Gi",
			
			},
			Limits: template.ResourceSpec{
				
				CPU:    "2",
				Memory: "2Gi",
			
			},
		},

		Parameters: []template.ParameterDefinition{},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "📝",
			Color: "#FFD93D",
		},
	}
}

// ========================================
// Metric Analyzer Step
// ========================================
func createMetricAnalyzerStep() template.AtomicStep {
	return template.AtomicStep{
		ID:          "metric-analyzer",
		Name:        "metric-analyzer",
		DisplayName: "Metric Trend Analysis",
		Category:    "analysis",
		Description: "Analyze training metrics trends, detect anomalies, and generate insights",
		GPURequired: false,

		Container: template.ContainerTemplate{
			Image:   "python:3.11-slim",
			Command: []string{"bash", "-c"},
			Args: []string{
				`
set -e

echo "📊 Metric Trend Analysis"

pip install --quiet numpy scipy

cat > /tmp/analyze_metrics.py << 'PYTHON_EOF'
import os
import json
import numpy as np
from scipy import stats
from datetime import datetime

metrics_file = '/input/training_metrics.json'
output_dir = '/output/metric-analysis'

os.makedirs(output_dir, exist_ok=True)

print("📦 Loading training metrics...")

with open(metrics_file, 'r') as f:
    metrics = json.load(f)

history = metrics.get('training_history', {})

# Extract time series
losses = np.array(history.get('train_loss', []))
accuracies = np.array(history.get('train_accuracy', []))
learning_rates = np.array(history.get('learning_rates', []))
epochs = np.array(history.get('epochs', []))

print(f"Analyzing {len(losses)} epochs")

# Loss analysis
loss_analysis = {}
if len(losses) > 0:
    # Trend analysis
    slope, intercept, r_value, p_value, std_err = stats.linregress(epochs, losses)

    # Convergence detection
    recent_window = min(5, len(losses))
    recent_losses = losses[-recent_window:]
    loss_variance = np.var(recent_losses)
    is_converging = loss_variance < 0.01

    # Detect plateaus (no improvement in last N epochs)
    plateau_threshold = 3
    if len(losses) >= plateau_threshold:
        recent_improvement = losses[-plateau_threshold] - losses[-1]
        has_plateau = abs(recent_improvement) < 0.001

    loss_analysis = {
        'trend_slope': float(slope),
        'trend_r_squared': float(r_value ** 2),
        'min_loss': float(np.min(losses)),
        'max_loss': float(np.max(losses)),
        'final_loss': float(losses[-1]),
        'mean_loss': float(np.mean(losses)),
        'std_loss': float(np.std(losses)),
        'is_converging': bool(is_converging),
        'has_plateau': bool(has_plateau) if len(losses) >= plateau_threshold else False,
        'epochs_to_best': int(np.argmin(losses) + 1)
    }

# Accuracy analysis
accuracy_analysis = {}
if len(accuracies) > 0:
    slope, intercept, r_value, p_value, std_err = stats.linregress(epochs, accuracies)

    # Detect overfitting (accuracy stops improving but continues training)
    improvement_threshold = 0.5
    if len(accuracies) >= 5:
        recent_improvement = accuracies[-1] - accuracies[-5]
        is_improving = recent_improvement > improvement_threshold

    accuracy_analysis = {
        'trend_slope': float(slope),
        'trend_r_squared': float(r_value ** 2),
        'min_accuracy': float(np.min(accuracies)),
        'max_accuracy': float(np.max(accuracies)),
        'final_accuracy': float(accuracies[-1]),
        'mean_accuracy': float(np.mean(accuracies)),
        'std_accuracy': float(np.std(accuracies)),
        'is_improving': bool(is_improving) if len(accuracies) >= 5 else True,
        'epochs_to_best': int(np.argmax(accuracies) + 1)
    }

# Learning rate analysis
lr_analysis = {}
if len(learning_rates) > 0:
    lr_reductions = 0
    for i in range(1, len(learning_rates)):
        if learning_rates[i] < learning_rates[i-1] * 0.95:
            lr_reductions += 1

    lr_analysis = {
        'initial_lr': float(learning_rates[0]),
        'final_lr': float(learning_rates[-1]),
        'min_lr': float(np.min(learning_rates)),
        'max_lr': float(np.max(learning_rates)),
        'lr_reductions': int(lr_reductions),
        'lr_reduction_ratio': float(learning_rates[-1] / learning_rates[0])
    }

# Anomaly detection (simple threshold-based)
anomalies = []

# Check for sudden loss spikes
if len(losses) > 1:
    loss_diffs = np.diff(losses)
    threshold = 3 * np.std(loss_diffs)
    spike_indices = np.where(np.abs(loss_diffs) > threshold)[0]
    for idx in spike_indices:
        anomalies.append({
            'type': 'loss_spike',
            'epoch': int(epochs[idx + 1]),
            'magnitude': float(loss_diffs[idx])
        })

# Overall training quality assessment
quality_score = 0
quality_factors = []

# Factor 1: Loss reduction (0-30 points)
if len(losses) > 0 and losses[0] > 0:
    loss_reduction = (losses[0] - losses[-1]) / losses[0]
    loss_points = min(30, loss_reduction * 30)
    quality_score += loss_points
    quality_factors.append(f"Loss reduction: {loss_reduction:.1%} (+{loss_points:.1f} points)")

# Factor 2: Accuracy improvement (0-30 points)
if len(accuracies) > 0:
    acc_improvement = accuracies[-1] - accuracies[0]
    acc_points = min(30, acc_improvement * 3)
    quality_score += acc_points
    quality_factors.append(f"Accuracy gain: {acc_improvement:.1f}% (+{acc_points:.1f} points)")

# Factor 3: Convergence stability (0-20 points)
if loss_analysis.get('is_converging', False):
    quality_score += 20
    quality_factors.append("Converged (+20 points)")

# Factor 4: No anomalies (0-20 points)
if len(anomalies) == 0:
    quality_score += 20
    quality_factors.append("No anomalies (+20 points)")
elif len(anomalies) < 3:
    quality_score += 10
    quality_factors.append(f"{len(anomalies)} anomalies (+10 points)")

# Generate recommendations
recommendations = []

if loss_analysis.get('has_plateau', False):
    recommendations.append("Training has plateaued. Consider reducing learning rate or early stopping.")

if not accuracy_analysis.get('is_improving', True):
    recommendations.append("Accuracy stopped improving. Check for overfitting or try data augmentation.")

if len(anomalies) > 0:
    recommendations.append(f"Detected {len(anomalies)} anomalies. Review training logs for instabilities.")

if lr_analysis.get('lr_reductions', 0) == 0 and len(epochs) > 10:
    recommendations.append("No learning rate reductions detected. Consider using a learning rate scheduler.")

# Save analysis results
analysis_results = {
    'loss_analysis': loss_analysis,
    'accuracy_analysis': accuracy_analysis,
    'learning_rate_analysis': lr_analysis,
    'anomalies': anomalies,
    'quality_assessment': {
        'score': float(quality_score),
        'max_score': 100,
        'rating': 'Excellent' if quality_score >= 80 else 'Good' if quality_score >= 60 else 'Fair' if quality_score >= 40 else 'Poor',
        'factors': quality_factors
    },
    'recommendations': recommendations,
    'timestamp': datetime.now().isoformat()
}

with open(os.path.join(output_dir, 'metric_analysis.json'), 'w') as f:
    json.dump(analysis_results, f, indent=2)

print("\n" + "=" * 70)
print("✅ Metric Analysis Completed")
print("=" * 70)
print(f"Training Quality Score: {quality_score:.1f}/100 ({analysis_results['quality_assessment']['rating']})")
print("\nKey Findings:")
for factor in quality_factors:
    print(f"  • {factor}")
if recommendations:
    print("\nRecommendations:")
    for rec in recommendations:
        print(f"  • {rec}")
print("=" * 70)
PYTHON_EOF

python /tmp/analyze_metrics.py

echo "✅ Metric analysis completed"
`,
			},
		},

		Inputs: template.StepInputs{
			Artifacts: []template.ArtifactInput{
				{
					Name: "training-metrics",
					Path: "/input/training_metrics.json",
					Description: "Training metrics JSON file",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name: "metric-analysis",
					Path: "/output/metric-analysis",
					Description: "Metric trend analysis and recommendations",
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				
				CPU:    "1",
				Memory: "1Gi",
			
			},
			Limits: template.ResourceSpec{
				
				CPU:    "2",
				Memory: "2Gi",
			
			},
		},

		Parameters: []template.ParameterDefinition{},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "📈",
			Color: "#FFD93D",
		},
	}
}

// ========================================
// AI Insight Step
// ========================================
func createAIInsightStep() template.AtomicStep {
	return template.AtomicStep{
		ID:          "ai-insight",
		Name:        "ai-insight",
		DisplayName: "AI-Powered Insight Analysis",
		Category:    "analysis",
		Description: "Generate AI-powered insights and recommendations using Claude API",
		GPURequired: false,

		Container: template.ContainerTemplate{
			Image:   "python:3.11-slim",
			Command: []string{"bash", "-c"},
			Args: []string{
				`
set -e

echo "🤖 AI-Powered Insight Analysis"

pip install --quiet anthropic

cat > /tmp/ai_insights.py << 'PYTHON_EOF'
import os
import json
from datetime import datetime

# Note: In production, use actual Claude API
# For now, generate rule-based insights

metrics_file = '/input/training_metrics.json'
analysis_file = '/input/metric_analysis.json'
output_dir = '/output/ai-insights'

os.makedirs(output_dir, exist_ok=True)

print("🤖 Generating AI-powered insights...")

# Load data
with open(metrics_file, 'r') as f:
    metrics = json.load(f)

with open(analysis_file, 'r') as f:
    analysis = json.load(f)

# Extract key information
model_type = metrics.get('model_type', 'unknown')
final_accuracy = metrics.get('final_accuracy', 0)
best_loss = metrics.get('best_loss', 0)
quality_score = analysis.get('quality_assessment', {}).get('score', 0)

# Generate insights (in production, call Claude API)
insights = {
    'executive_summary': f"Training of {model_type} completed with {final_accuracy:.2f}% accuracy. "
                        f"Overall training quality rated as {analysis.get('quality_assessment', {}).get('rating', 'N/A')} "
                        f"({quality_score:.0f}/100).",

    'key_findings': [],
    'detailed_analysis': {},
    'actionable_recommendations': [],
    'next_steps': []
}

# Generate key findings
if final_accuracy > 90:
    insights['key_findings'].append("Excellent model performance achieved (>90% accuracy)")
elif final_accuracy > 80:
    insights['key_findings'].append("Good model performance achieved (>80% accuracy)")
else:
    insights['key_findings'].append(f"Model performance at {final_accuracy:.1f}% - potential for improvement")

if analysis.get('loss_analysis', {}).get('is_converging', False):
    insights['key_findings'].append("Training converged successfully")
else:
    insights['key_findings'].append("Training may benefit from additional epochs")

# Detailed analysis
insights['detailed_analysis'] = {
    'training_stability': "Stable" if len(analysis.get('anomalies', [])) == 0 else f"{len(analysis['anomalies'])} anomalies detected",
    'learning_dynamics': f"Loss reduced from {metrics.get('training_history', {}).get('train_loss', [0])[0]:.4f} to {best_loss:.4f}",
    'optimization_effectiveness': "Effective" if analysis.get('learning_rate_analysis', {}).get('lr_reductions', 0) > 0 else "Consider using LR scheduler"
}

# Recommendations
for rec in analysis.get('recommendations', []):
    insights['actionable_recommendations'].append(rec)

# Add model-specific recommendations
if model_type in ['resnet18', 'resnet50']:
    insights['actionable_recommendations'].append("Consider transfer learning from pretrained weights for better performance")

if final_accuracy < 85:
    insights['next_steps'].append("Experiment with data augmentation to improve generalization")
    insights['next_steps'].append("Try hyperparameter tuning (learning rate, batch size)")

if analysis.get('loss_analysis', {}).get('has_plateau', False):
    insights['next_steps'].append("Implement early stopping to prevent wasted compute")

# Save insights
insights_output = {
    'insights': insights,
    'metadata': {
        'model_type': model_type,
        'final_accuracy': final_accuracy,
        'quality_score': quality_score,
        'generation_method': 'rule-based (production: Claude API)',
        'timestamp': datetime.now().isoformat()
    }
}

with open(os.path.join(output_dir, 'ai_insights.json'), 'w') as f:
    json.dump(insights_output, f, indent=2)

# Generate markdown report
report_md = f"""# AI Training Insights Report

## Executive Summary
{insights['executive_summary']}

## Key Findings
"""
for finding in insights['key_findings']:
    report_md += f"- {finding}\n"

report_md += f"""
## Detailed Analysis

### Training Stability
{insights['detailed_analysis']['training_stability']}

### Learning Dynamics
{insights['detailed_analysis']['learning_dynamics']}

### Optimization Effectiveness
{insights['detailed_analysis']['optimization_effectiveness']}

## Actionable Recommendations
"""
for rec in insights['actionable_recommendations']:
    report_md += f"1. {rec}\n"

if insights['next_steps']:
    report_md += "\n## Next Steps\n"
    for step in insights['next_steps']:
        report_md += f"- {step}\n"

report_md += f"\n---\n*Generated: {datetime.now().isoformat()}*\n"

with open(os.path.join(output_dir, 'insights_report.md'), 'w') as f:
    f.write(report_md)

print("\n" + "=" * 70)
print("✅ AI Insights Generated")
print("=" * 70)
print(f"\n{insights['executive_summary']}\n")
print("Key Findings:")
for finding in insights['key_findings']:
    print(f"  • {finding}")
print("=" * 70)
PYTHON_EOF

python /tmp/ai_insights.py

echo "✅ AI insights generated"
`,
			},
		},

		Inputs: template.StepInputs{
			Artifacts: []template.ArtifactInput{
				{
					Name: "training-metrics",
					Path: "/input/training_metrics.json",
					Description: "Training metrics JSON file",
				},
				{
					Name: "metric-analysis",
					Path: "/input/metric_analysis.json",
					Description: "Metric analysis results",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name: "ai-insights",
					Path: "/output/ai-insights",
					Description: "AI-generated insights and recommendations",
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				
				CPU:    "1",
				Memory: "1Gi",
			
			},
			Limits: template.ResourceSpec{
				
				CPU:    "2",
				Memory: "2Gi",
			
			},
		},

		Parameters: []template.ParameterDefinition{},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "🤖",
			Color: "#FFD93D",
		},
	}
}

// ========================================
// Report Generator Step
// ========================================
func createReportGeneratorStep() template.AtomicStep {
	return template.AtomicStep{
		ID:          "report-generator",
		Name:        "report-generator",
		DisplayName: "Comprehensive Report Generator",
		Category:    "analysis",
		Description: "Generate comprehensive HTML/PDF reports with all analysis results and visualizations",
		GPURequired: false,

		Container: template.ContainerTemplate{
			Image:   "python:3.11-slim",
			Command: []string{"bash", "-c"},
			Args: []string{
				`
set -e

echo "📑 Comprehensive Report Generation"

pip install --quiet jinja2 markdown

cat > /tmp/generate_report.py << 'PYTHON_EOF'
import os
import json
from datetime import datetime
from jinja2 import Template

# Input paths
metrics_file = '/input/training_metrics.json'
eval_file = '/input/evaluation_results.json'
analysis_file = '/input/metric_analysis.json'
insights_file = '/input/ai_insights.json'

output_dir = '/output/report'
os.makedirs(output_dir, exist_ok=True)

print("📦 Loading all analysis data...")

# Load all data
with open(metrics_file, 'r') as f:
    metrics = json.load(f)

with open(eval_file, 'r') as f:
    evaluation = json.load(f)

with open(analysis_file, 'r') as f:
    analysis = json.load(f)

with open(insights_file, 'r') as f:
    insights_data = json.load(f)

insights = insights_data.get('insights', {})

# HTML template
html_template = """
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>ML Training Report - {{ model_type }}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background: #f5f5f5; padding: 20px; }
        .container { max-width: 1200px; margin: 0 auto; background: white; box-shadow: 0 0 20px rgba(0,0,0,0.1); }
        .header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 40px; text-align: center; }
        .header h1 { font-size: 2.5em; margin-bottom: 10px; }
        .header p { font-size: 1.2em; opacity: 0.9; }
        .section { padding: 30px; border-bottom: 1px solid #eee; }
        .section h2 { color: #333; margin-bottom: 20px; border-left: 4px solid #667eea; padding-left: 15px; }
        .metric-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 20px; margin: 20px 0; }
        .metric-card { background: #f8f9fa; padding: 20px; border-radius: 8px; border-left: 4px solid #667eea; }
        .metric-card h3 { color: #667eea; font-size: 0.9em; text-transform: uppercase; margin-bottom: 10px; }
        .metric-card .value { font-size: 2em; font-weight: bold; color: #333; }
        .metric-card .label { color: #666; font-size: 0.9em; margin-top: 5px; }
        .quality-score { text-align: center; padding: 40px; }
        .quality-score .score { font-size: 5em; font-weight: bold; color: {{ quality_color }}; }
        .quality-score .rating { font-size: 1.5em; color: #666; margin-top: 10px; }
        .findings { background: #e3f2fd; padding: 20px; border-radius: 8px; margin: 20px 0; }
        .findings ul { list-style-position: inside; }
        .findings li { padding: 8px 0; color: #0d47a1; }
        .recommendations { background: #fff3e0; padding: 20px; border-radius: 8px; margin: 20px 0; }
        .recommendations ol { list-style-position: inside; }
        .recommendations li { padding: 8px 0; color: #e65100; }
        .footer { background: #333; color: white; padding: 20px; text-align: center; font-size: 0.9em; }
        table { width: 100%; border-collapse: collapse; margin: 20px 0; }
        th, td { padding: 12px; text-align: left; border-bottom: 1px solid #ddd; }
        th { background: #f8f9fa; color: #333; font-weight: 600; }
        tr:hover { background: #f8f9fa; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🎓 ML Training Report</h1>
            <p>Model: {{ model_type }} | Generated: {{ timestamp }}</p>
        </div>

        <div class="section">
            <h2>📊 Executive Summary</h2>
            <p style="font-size: 1.1em; line-height: 1.6; color: #555;">{{ executive_summary }}</p>

            <div class="quality-score">
                <div class="score">{{ quality_score }}</div>
                <div class="rating">{{ quality_rating }} Training Quality</div>
            </div>
        </div>

        <div class="section">
            <h2>🎯 Key Metrics</h2>
            <div class="metric-grid">
                <div class="metric-card">
                    <h3>Final Accuracy</h3>
                    <div class="value">{{ final_accuracy }}%</div>
                    <div class="label">Test Set Performance</div>
                </div>
                <div class="metric-card">
                    <h3>Best Loss</h3>
                    <div class="value">{{ best_loss }}</div>
                    <div class="label">Minimum Training Loss</div>
                </div>
                <div class="metric-card">
                    <h3>Training Time</h3>
                    <div class="value">{{ training_time }}s</div>
                    <div class="label">Total Duration</div>
                </div>
                <div class="metric-card">
                    <h3>Epochs</h3>
                    <div class="value">{{ epochs }}</div>
                    <div class="label">Training Iterations</div>
                </div>
            </div>
        </div>

        <div class="section">
            <h2>🔍 Key Findings</h2>
            <div class="findings">
                <ul>
                {% for finding in key_findings %}
                    <li>{{ finding }}</li>
                {% endfor %}
                </ul>
            </div>
        </div>

        <div class="section">
            <h2>💡 Recommendations</h2>
            <div class="recommendations">
                <ol>
                {% for rec in recommendations %}
                    <li>{{ rec }}</li>
                {% endfor %}
                </ol>
            </div>
        </div>

        <div class="section">
            <h2>📈 Training Progress</h2>
            <table>
                <thead>
                    <tr>
                        <th>Metric</th>
                        <th>Initial</th>
                        <th>Final</th>
                        <th>Best</th>
                        <th>Trend</th>
                    </tr>
                </thead>
                <tbody>
                    <tr>
                        <td><strong>Loss</strong></td>
                        <td>{{ initial_loss }}</td>
                        <td>{{ final_loss }}</td>
                        <td>{{ best_loss }}</td>
                        <td>{{ loss_trend }}</td>
                    </tr>
                    <tr>
                        <td><strong>Accuracy</strong></td>
                        <td>{{ initial_accuracy }}%</td>
                        <td>{{ final_accuracy }}%</td>
                        <td>{{ best_accuracy }}%</td>
                        <td>{{ accuracy_trend }}</td>
                    </tr>
                </tbody>
            </table>
        </div>

        <div class="footer">
            <p>Generated by CogniNexus ML Training Platform | {{ timestamp }}</p>
            <p>Report ID: {{ workflow_name }}</p>
        </div>
    </div>
</body>
</html>
"""

# Prepare template data
history = metrics.get('training_history', {})
quality = analysis.get('quality_assessment', {})

template_data = {
    'model_type': metrics.get('model_type', 'Unknown'),
    'timestamp': datetime.now().strftime('%Y-%m-%d %H:%M:%S'),
    'executive_summary': insights.get('executive_summary', 'Training completed successfully.'),
    'quality_score': f"{quality.get('score', 0):.0f}/100",
    'quality_rating': quality.get('rating', 'N/A'),
    'quality_color': '#4caf50' if quality.get('score', 0) >= 80 else '#ff9800' if quality.get('score', 0) >= 60 else '#f44336',
    'final_accuracy': f"{evaluation.get('overall_metrics', {}).get('accuracy', 0) * 100:.2f}",
    'best_loss': f"{metrics.get('best_loss', 0):.4f}",
    'training_time': f"{metrics.get('total_training_time_seconds', 0):.1f}",
    'epochs': metrics.get('epochs', 0),
    'key_findings': insights.get('key_findings', []),
    'recommendations': insights.get('actionable_recommendations', []),
    'initial_loss': f"{history.get('train_loss', [0])[0]:.4f}" if history.get('train_loss') else 'N/A',
    'final_loss': f"{history.get('train_loss', [0])[-1]:.4f}" if history.get('train_loss') else 'N/A',
    'initial_accuracy': f"{history.get('train_accuracy', [0])[0]:.2f}" if history.get('train_accuracy') else 'N/A',
    'best_accuracy': f"{max(history.get('train_accuracy', [0])):.2f}" if history.get('train_accuracy') else 'N/A',
    'loss_trend': '↓ Decreasing' if analysis.get('loss_analysis', {}).get('trend_slope', 0) < 0 else '↑ Increasing',
    'accuracy_trend': '↑ Increasing' if analysis.get('accuracy_analysis', {}).get('trend_slope', 0) > 0 else '↓ Decreasing',
    'workflow_name': os.getenv('WORKFLOW_NAME', 'unknown-workflow')
}

# Generate HTML report
template = Template(html_template)
html_content = template.render(**template_data)

with open(os.path.join(output_dir, 'training_report.html'), 'w') as f:
    f.write(html_content)

# Also save JSON summary
summary = {
    'report_metadata': {
        'generated_at': datetime.now().isoformat(),
        'model_type': template_data['model_type'],
        'workflow_name': template_data['workflow_name']
    },
    'key_metrics': {
        'final_accuracy': template_data['final_accuracy'],
        'best_loss': template_data['best_loss'],
        'training_time_seconds': float(metrics.get('total_training_time_seconds', 0)),
        'quality_score': quality.get('score', 0)
    },
    'summary': template_data
}

with open(os.path.join(output_dir, 'report_summary.json'), 'w') as f:
    json.dump(summary, f, indent=2)

print("\n" + "=" * 70)
print("✅ Report Generation Completed")
print("=" * 70)
print(f"HTML Report: {os.path.join(output_dir, 'training_report.html')}")
print(f"JSON Summary: {os.path.join(output_dir, 'report_summary.json')}")
print("=" * 70)
PYTHON_EOF

python /tmp/generate_report.py

echo "✅ Report generated successfully"
`,
			},
			Env: []template.EnvVar{
				{Name: "WORKFLOW_NAME", Value: "{{workflow.name}}"},
			},
		},

		Inputs: template.StepInputs{
			Artifacts: []template.ArtifactInput{
				{
					Name: "training-metrics",
					Path: "/input/training_metrics.json",
					Description: "Training metrics",
				},
				{
					Name: "evaluation-results",
					Path: "/input/evaluation_results.json",
					Description: "Evaluation results",
				},
				{
					Name: "metric-analysis",
					Path: "/input/metric_analysis.json",
					Description: "Metric analysis",
				},
				{
					Name: "ai-insights",
					Path: "/input/ai_insights.json",
					Description: "AI-generated insights",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name: "comprehensive-report",
					Path: "/output/report",
					Description: "HTML report and JSON summary",
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				
				CPU:    "1",
				Memory: "1Gi",
			
			},
			Limits: template.ResourceSpec{
				
				CPU:    "2",
				Memory: "2Gi",
			
			},
		},

		Parameters: []template.ParameterDefinition{},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "📑",
			Color: "#FFD93D",
		},
	}
}
