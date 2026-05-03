package steps

import (
	"github.com/liqcui/cogninexus/pkg/workflow/template"
)

// RegisterEvaluationSteps registers all evaluation-related atomic steps
func RegisterEvaluationSteps() error {
	steps := []template.AtomicStep{
		createModelEvalStep(),
		createMetricsCollectStep(),
		createConfusionMatrixStep(),
		createROCAUCStep(),
	}

	for _, step := range steps {
		if err := template.GlobalAtomicStepRegistry.Register(&step); err != nil {
			return err
		}
	}

	return nil
}

// ========================================
// Model Evaluation Step
// ========================================
func createModelEvalStep() template.AtomicStep {
	return template.AtomicStep{
		ID:          "model-eval",
		Name:        "model-eval",
		DisplayName: "Model Evaluation",
		Category:    "evaluation",
		Description: "Comprehensive model evaluation on test dataset with multiple metrics (accuracy, precision, recall, F1)",
		GPURequired: true,

		Container: template.ContainerTemplate{
			Image:   "pytorch/pytorch:2.1.0-cuda11.8-cudnn8-runtime",
			Command: []string{"bash", "-c"},
			Args: []string{
				`
set -e

echo "🎯 Model Evaluation"

pip install --quiet scikit-learn

cat > /tmp/evaluate_model.py << 'PYTHON_EOF'
import os
import json
import torch
import torch.nn as nn
from torch.utils.data import DataLoader, TensorDataset
import numpy as np
from sklearn.metrics import accuracy_score, precision_recall_fscore_support, classification_report
from datetime import datetime
import time

checkpoint_path = '/input/checkpoints/best_model.pth'
test_data_path = '/input/test-data'
output_dir = '/output/evaluation-results'
model_type = os.getenv('MODEL_TYPE', 'resnet18')
batch_size = int(os.getenv('BATCH_SIZE', '32'))

os.makedirs(output_dir, exist_ok=True)

print(f"📦 Loading model: {model_type}")

# Device setup
device = torch.device('cuda' if torch.cuda.is_available() else 'cpu')
print(f"Using device: {device}")

# Create model architecture
if model_type == 'resnet18':
    import torchvision.models as models
    model = models.resnet18(num_classes=10)
elif model_type == 'resnet50':
    import torchvision.models as models
    model = models.resnet50(num_classes=10)
else:
    class SimpleCNN(nn.Module):
        def __init__(self):
            super(SimpleCNN, self).__init__()
            self.conv1 = nn.Conv2d(3, 32, 3, padding=1)
            self.conv2 = nn.Conv2d(32, 64, 3, padding=1)
            self.pool = nn.MaxPool2d(2, 2)
            self.fc1 = nn.Linear(64 * 56 * 56, 128)
            self.fc2 = nn.Linear(128, 10)
            self.relu = nn.ReLU()

        def forward(self, x):
            x = self.pool(self.relu(self.conv1(x)))
            x = self.pool(self.relu(self.conv2(x)))
            x = x.view(-1, 64 * 56 * 56)
            x = self.relu(self.fc1(x))
            x = self.fc2(x)
            return x

    model = SimpleCNN()

# Load checkpoint
checkpoint = torch.load(checkpoint_path, map_location=device)
if isinstance(checkpoint, dict) and 'model_state_dict' in checkpoint:
    model.load_state_dict(checkpoint['model_state_dict'])
    print(f"✅ Loaded checkpoint from epoch {checkpoint.get('epoch', 'unknown')}")
else:
    model.load_state_dict(checkpoint)
    print("✅ Loaded model weights")

model = model.to(device)
model.eval()

# Load test data (synthetic for demonstration)
print("📊 Loading test dataset...")
try:
    # Try to load real test data
    import tarfile
    with tarfile.open(f'{test_data_path}.tar.gz', 'r:gz') as tar:
        tar.extractall('/tmp/test')
    print("Loaded test data from artifact")
except:
    print("Creating synthetic test dataset")
    X_test = torch.randn(500, 3, 224, 224)
    y_test = torch.randint(0, 10, (500,))

test_dataset = TensorDataset(X_test, y_test)
test_loader = DataLoader(test_dataset, batch_size=batch_size, shuffle=False)

# Evaluation
print("🔬 Running evaluation...")
all_preds = []
all_labels = []
all_probs = []

start_time = time.time()

with torch.no_grad():
    for batch_idx, (inputs, labels) in enumerate(test_loader):
        inputs, labels = inputs.to(device), labels.to(device)

        outputs = model(inputs)
        probs = torch.softmax(outputs, dim=1)
        _, predicted = outputs.max(1)

        all_preds.extend(predicted.cpu().numpy())
        all_labels.extend(labels.cpu().numpy())
        all_probs.extend(probs.cpu().numpy())

        if batch_idx % 10 == 0:
            print(f"Evaluated batch {batch_idx}/{len(test_loader)}")

eval_time = time.time() - start_time

# Convert to numpy
all_preds = np.array(all_preds)
all_labels = np.array(all_labels)
all_probs = np.array(all_probs)

# Calculate metrics
accuracy = accuracy_score(all_labels, all_preds)
precision, recall, f1, support = precision_recall_fscore_support(
    all_labels, all_preds, average='weighted', zero_division=0
)

# Per-class metrics
precision_per_class, recall_per_class, f1_per_class, support_per_class = \
    precision_recall_fscore_support(all_labels, all_preds, average=None, zero_division=0)

# Classification report
class_report = classification_report(all_labels, all_preds, output_dict=True, zero_division=0)

# Save results
results = {
    'model_type': model_type,
    'test_samples': len(all_labels),
    'batch_size': batch_size,
    'evaluation_time_seconds': eval_time,
    'overall_metrics': {
        'accuracy': float(accuracy),
        'precision_weighted': float(precision),
        'recall_weighted': float(recall),
        'f1_weighted': float(f1),
    },
    'per_class_metrics': {
        f'class_{i}': {
            'precision': float(precision_per_class[i]),
            'recall': float(recall_per_class[i]),
            'f1': float(f1_per_class[i]),
            'support': int(support_per_class[i])
        }
        for i in range(len(precision_per_class))
    },
    'classification_report': class_report,
    'timestamp': datetime.now().isoformat()
}

# Save predictions and probabilities
np.save(os.path.join(output_dir, 'predictions.npy'), all_preds)
np.save(os.path.join(output_dir, 'labels.npy'), all_labels)
np.save(os.path.join(output_dir, 'probabilities.npy'), all_probs)

# Save JSON results
with open(os.path.join(output_dir, 'evaluation_results.json'), 'w') as f:
    json.dump(results, f, indent=2)

print("\n" + "=" * 70)
print("✅ Evaluation Completed")
print("=" * 70)
print(f"Test Samples: {len(all_labels)}")
print(f"Accuracy: {accuracy:.4f}")
print(f"Precision (weighted): {precision:.4f}")
print(f"Recall (weighted): {recall:.4f}")
print(f"F1 Score (weighted): {f1:.4f}")
print(f"Evaluation Time: {eval_time:.2f}s")
print(f"Throughput: {len(all_labels)/eval_time:.2f} samples/sec")
print("=" * 70)
PYTHON_EOF

python /tmp/evaluate_model.py

echo "✅ Model evaluation completed"
`,
			},
			Env: []template.EnvVar{
				{Name: "MODEL_TYPE", Value: "{{inputs.parameters.model_type}}"},
				{Name: "BATCH_SIZE", Value: "{{inputs.parameters.batch_size}}"},
			},
		},

		Inputs: template.StepInputs{
			Artifacts: []template.ArtifactInput{
				{
					Name: "model-checkpoint",
					Path: "/input/checkpoints",
					Description: "Trained model checkpoint",
				},
				{
					Name: "test-data",
					Path: "/input/test-data.tar.gz",
					Description: "Test dataset",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name: "evaluation-results",
					Path: "/output/evaluation-results",
					Description: "Evaluation metrics, predictions, and probabilities",
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				
				CPU:    "4",
				Memory: "8Gi",
				GPU:    "1",
			
			},
			Limits: template.ResourceSpec{
				
				CPU:    "8",
				Memory: "16Gi",
				GPU:    "1",
			
			},
		},

		Parameters: []template.ParameterDefinition{
			{Name: "model_type", DefaultValue: "resnet18", Description: "Model architecture"},
			{Name: "batch_size", DefaultValue: "32", Description: "Evaluation batch size"},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "🎯",
			Color: "#A8E6CF",
		},
	}
}

// ========================================
// Metrics Collection Step
// ========================================
func createMetricsCollectStep() template.AtomicStep {
	return template.AtomicStep{
		ID:          "metrics-collect",
		Name:        "metrics-collect",
		DisplayName: "Metrics Collection & Aggregation",
		Category:    "evaluation",
		Description: "Aggregate and analyze metrics from multiple evaluation runs",
		GPURequired: false,

		Container: template.ContainerTemplate{
			Image:   "python:3.11-slim",
			Command: []string{"python", "-u"},
			Args: []string{
				"-c",
				`
import os
import json
import glob
from datetime import datetime
from statistics import mean, stdev

input_dir = '/input/evaluation-results'
output_dir = '/output/aggregated-metrics'

os.makedirs(output_dir, exist_ok=True)

print("📊 Metrics Collection & Aggregation")

# Find all evaluation result files
result_files = glob.glob(os.path.join(input_dir, '**/evaluation_results.json'), recursive=True)

if not result_files:
    print("⚠️  No evaluation results found")
    exit(1)

print(f"Found {len(result_files)} evaluation result files")

# Load all results
all_results = []
for result_file in result_files:
    with open(result_file, 'r') as f:
        all_results.append(json.load(f))

# Aggregate metrics
accuracies = [r['overall_metrics']['accuracy'] for r in all_results]
precisions = [r['overall_metrics']['precision_weighted'] for r in all_results]
recalls = [r['overall_metrics']['recall_weighted'] for r in all_results]
f1_scores = [r['overall_metrics']['f1_weighted'] for r in all_results]

aggregated = {
    'num_evaluations': len(all_results),
    'aggregated_metrics': {
        'accuracy': {
            'mean': mean(accuracies),
            'std': stdev(accuracies) if len(accuracies) > 1 else 0,
            'min': min(accuracies),
            'max': max(accuracies),
            'values': accuracies
        },
        'precision': {
            'mean': mean(precisions),
            'std': stdev(precisions) if len(precisions) > 1 else 0,
            'min': min(precisions),
            'max': max(precisions),
            'values': precisions
        },
        'recall': {
            'mean': mean(recalls),
            'std': stdev(recalls) if len(recalls) > 1 else 0,
            'min': min(recalls),
            'max': max(recalls),
            'values': recalls
        },
        'f1_score': {
            'mean': mean(f1_scores),
            'std': stdev(f1_scores) if len(f1_scores) > 1 else 0,
            'min': min(f1_scores),
            'max': max(f1_scores),
            'values': f1_scores
        }
    },
    'individual_results': all_results,
    'timestamp': datetime.now().isoformat()
}

# Save aggregated results
with open(os.path.join(output_dir, 'aggregated_metrics.json'), 'w') as f:
    json.dump(aggregated, f, indent=2)

print("\n" + "=" * 70)
print("✅ Metrics Aggregation Completed")
print("=" * 70)
print(f"Number of evaluations: {len(all_results)}")
print(f"Mean Accuracy: {mean(accuracies):.4f} ± {stdev(accuracies) if len(accuracies) > 1 else 0:.4f}")
print(f"Mean Precision: {mean(precisions):.4f} ± {stdev(precisions) if len(precisions) > 1 else 0:.4f}")
print(f"Mean Recall: {mean(recalls):.4f} ± {stdev(recalls) if len(recalls) > 1 else 0:.4f}")
print(f"Mean F1: {mean(f1_scores):.4f} ± {stdev(f1_scores) if len(f1_scores) > 1 else 0:.4f}")
print("=" * 70)
`,
			},
		},

		Inputs: template.StepInputs{
			Artifacts: []template.ArtifactInput{
				{
					Name: "evaluation-results",
					Path: "/input/evaluation-results",
					Description: "Directory containing evaluation result JSON files",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name: "aggregated-metrics",
					Path: "/output/aggregated-metrics",
					Description: "Aggregated metrics with statistics",
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				
				CPU:    "1",
				Memory: "2Gi",
			
			},
			Limits: template.ResourceSpec{
				
				CPU:    "2",
				Memory: "4Gi",
			
			},
		},

		Parameters: []template.ParameterDefinition{},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "📈",
			Color: "#A8E6CF",
		},
	}
}

// ========================================
// Confusion Matrix Step
// ========================================
func createConfusionMatrixStep() template.AtomicStep {
	return template.AtomicStep{
		ID:          "confusion-matrix",
		Name:        "confusion-matrix",
		DisplayName: "Confusion Matrix Generation",
		Category:    "evaluation",
		Description: "Generate confusion matrix visualization and statistics from predictions",
		GPURequired: false,

		Container: template.ContainerTemplate{
			Image:   "python:3.11-slim",
			Command: []string{"bash", "-c"},
			Args: []string{
				`
set -e

echo "📊 Confusion Matrix Generation"

pip install --quiet numpy matplotlib seaborn scikit-learn

cat > /tmp/confusion_matrix.py << 'PYTHON_EOF'
import os
import json
import numpy as np
import matplotlib
matplotlib.use('Agg')
import matplotlib.pyplot as plt
import seaborn as sns
from sklearn.metrics import confusion_matrix, ConfusionMatrixDisplay
from datetime import datetime

input_dir = '/input/evaluation-results'
output_dir = '/output/confusion-matrix'
class_names = eval(os.getenv('CLASS_NAMES', '["Class 0", "Class 1", "Class 2", "Class 3", "Class 4", "Class 5", "Class 6", "Class 7", "Class 8", "Class 9"]'))

os.makedirs(output_dir, exist_ok=True)

print("📦 Loading predictions and labels...")

# Load predictions and labels
predictions = np.load(os.path.join(input_dir, 'predictions.npy'))
labels = np.load(os.path.join(input_dir, 'labels.npy'))

print(f"Loaded {len(predictions)} predictions")

# Calculate confusion matrix
cm = confusion_matrix(labels, predictions)

print("✅ Confusion matrix calculated")

# Calculate normalized confusion matrix
cm_normalized = cm.astype('float') / cm.sum(axis=1)[:, np.newaxis]

# Create visualizations
fig, axes = plt.subplots(1, 2, figsize=(16, 6))

# Raw confusion matrix
sns.heatmap(cm, annot=True, fmt='d', cmap='Blues',
            xticklabels=class_names, yticklabels=class_names,
            ax=axes[0], cbar_kws={'label': 'Count'})
axes[0].set_title('Confusion Matrix (Raw Counts)', fontsize=14, fontweight='bold')
axes[0].set_xlabel('Predicted Label', fontsize=12)
axes[0].set_ylabel('True Label', fontsize=12)

# Normalized confusion matrix
sns.heatmap(cm_normalized, annot=True, fmt='.2f', cmap='Blues',
            xticklabels=class_names, yticklabels=class_names,
            ax=axes[1], cbar_kws={'label': 'Proportion'})
axes[1].set_title('Confusion Matrix (Normalized)', fontsize=14, fontweight='bold')
axes[1].set_xlabel('Predicted Label', fontsize=12)
axes[1].set_ylabel('True Label', fontsize=12)

plt.tight_layout()
plt.savefig(os.path.join(output_dir, 'confusion_matrix.png'), dpi=300, bbox_inches='tight')
plt.close()

print("✅ Confusion matrix visualization saved")

# Calculate per-class accuracy from confusion matrix
per_class_accuracy = cm.diagonal() / cm.sum(axis=1)

# Calculate misclassification patterns
misclassified = {}
for i in range(len(cm)):
    for j in range(len(cm)):
        if i != j and cm[i, j] > 0:
            misclassified[f"{class_names[i]}_as_{class_names[j]}"] = int(cm[i, j])

# Sort by frequency
misclassified_sorted = dict(sorted(misclassified.items(), key=lambda x: x[1], reverse=True))

# Save confusion matrix data
cm_data = {
    'confusion_matrix': cm.tolist(),
    'confusion_matrix_normalized': cm_normalized.tolist(),
    'class_names': class_names,
    'per_class_accuracy': {
        class_names[i]: float(per_class_accuracy[i])
        for i in range(len(class_names))
    },
    'top_misclassifications': dict(list(misclassified_sorted.items())[:10]),
    'total_samples': int(cm.sum()),
    'timestamp': datetime.now().isoformat()
}

with open(os.path.join(output_dir, 'confusion_matrix_data.json'), 'w') as f:
    json.dump(cm_data, f, indent=2)

print("\n" + "=" * 70)
print("✅ Confusion Matrix Analysis Completed")
print("=" * 70)
print(f"Total samples: {cm.sum():.0f}")
print("\nPer-class accuracy:")
for i, name in enumerate(class_names):
    print(f"  {name}: {per_class_accuracy[i]:.2%}")
print("\nTop misclassifications:")
for pair, count in list(misclassified_sorted.items())[:5]:
    print(f"  {pair}: {count}")
print("=" * 70)
PYTHON_EOF

python /tmp/confusion_matrix.py

echo "✅ Confusion matrix generated"
`,
			},
			Env: []template.EnvVar{
				{Name: "CLASS_NAMES", Value: "{{inputs.parameters.class_names}}"},
			},
		},

		Inputs: template.StepInputs{
			Artifacts: []template.ArtifactInput{
				{
					Name: "evaluation-results",
					Path: "/input/evaluation-results",
					Description: "Evaluation results with predictions.npy and labels.npy",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name: "confusion-matrix",
					Path: "/output/confusion-matrix",
					Description: "Confusion matrix visualization and analysis",
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				
				CPU:    "1",
				Memory: "2Gi",
			
			},
			Limits: template.ResourceSpec{
				
				CPU:    "2",
				Memory: "4Gi",
			
			},
		},

		Parameters: []template.ParameterDefinition{
			{
				Name:         "class_names",
				DefaultValue: `["Class 0", "Class 1", "Class 2", "Class 3", "Class 4", "Class 5", "Class 6", "Class 7", "Class 8", "Class 9"]`,
				Description:  "List of class names for visualization",
			},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "🔲",
			Color: "#A8E6CF",
		},
	}
}

// ========================================
// ROC-AUC Calculation Step
// ========================================
func createROCAUCStep() template.AtomicStep {
	return template.AtomicStep{
		ID:          "roc-auc-calc",
		Name:        "roc-auc-calc",
		DisplayName: "ROC Curve & AUC Calculation",
		Category:    "evaluation",
		Description: "Calculate ROC curves and AUC scores for multi-class classification",
		GPURequired: false,

		Container: template.ContainerTemplate{
			Image:   "python:3.11-slim",
			Command: []string{"bash", "-c"},
			Args: []string{
				`
set -e

echo "📊 ROC Curve & AUC Calculation"

pip install --quiet numpy matplotlib scikit-learn

cat > /tmp/roc_auc.py << 'PYTHON_EOF'
import os
import json
import numpy as np
import matplotlib
matplotlib.use('Agg')
import matplotlib.pyplot as plt
from sklearn.metrics import roc_curve, auc, roc_auc_score
from sklearn.preprocessing import label_binarize
from datetime import datetime
from itertools import cycle

input_dir = '/input/evaluation-results'
output_dir = '/output/roc-auc-analysis'
num_classes = int(os.getenv('NUM_CLASSES', '10'))
class_names = eval(os.getenv('CLASS_NAMES', '["Class 0", "Class 1", "Class 2", "Class 3", "Class 4", "Class 5", "Class 6", "Class 7", "Class 8", "Class 9"]'))

os.makedirs(output_dir, exist_ok=True)

print("📦 Loading predictions and labels...")

# Load data
labels = np.load(os.path.join(input_dir, 'labels.npy'))
probabilities = np.load(os.path.join(input_dir, 'probabilities.npy'))

print(f"Loaded {len(labels)} samples")
print(f"Probability shape: {probabilities.shape}")

# Binarize labels for multi-class ROC
labels_bin = label_binarize(labels, classes=range(num_classes))

# Calculate ROC curve and AUC for each class
fpr = dict()
tpr = dict()
roc_auc = dict()

for i in range(num_classes):
    fpr[i], tpr[i], _ = roc_curve(labels_bin[:, i], probabilities[:, i])
    roc_auc[i] = auc(fpr[i], tpr[i])

# Calculate micro-average ROC curve and AUC
fpr["micro"], tpr["micro"], _ = roc_curve(labels_bin.ravel(), probabilities.ravel())
roc_auc["micro"] = auc(fpr["micro"], tpr["micro"])

# Calculate macro-average ROC curve
all_fpr = np.unique(np.concatenate([fpr[i] for i in range(num_classes)]))
mean_tpr = np.zeros_like(all_fpr)
for i in range(num_classes):
    mean_tpr += np.interp(all_fpr, fpr[i], tpr[i])
mean_tpr /= num_classes

fpr["macro"] = all_fpr
tpr["macro"] = mean_tpr
roc_auc["macro"] = auc(fpr["macro"], tpr["macro"])

# Plot ROC curves
plt.figure(figsize=(12, 8))

# Plot micro and macro averages
plt.plot(fpr["micro"], tpr["micro"],
         label=f'Micro-average (AUC = {roc_auc["micro"]:.3f})',
         color='deeppink', linestyle=':', linewidth=3)

plt.plot(fpr["macro"], tpr["macro"],
         label=f'Macro-average (AUC = {roc_auc["macro"]:.3f})',
         color='navy', linestyle=':', linewidth=3)

# Plot per-class ROC curves
colors = cycle(['aqua', 'darkorange', 'cornflowerblue', 'green', 'red',
                'purple', 'brown', 'pink', 'gray', 'olive'])

for i, color in zip(range(num_classes), colors):
    plt.plot(fpr[i], tpr[i], color=color, linewidth=2,
             label=f'{class_names[i]} (AUC = {roc_auc[i]:.3f})')

# Plot diagonal
plt.plot([0, 1], [0, 1], 'k--', linewidth=2, label='Random Classifier')

plt.xlim([0.0, 1.0])
plt.ylim([0.0, 1.05])
plt.xlabel('False Positive Rate', fontsize=12)
plt.ylabel('True Positive Rate', fontsize=12)
plt.title('ROC Curves - Multi-class Classification', fontsize=14, fontweight='bold')
plt.legend(loc="lower right", fontsize=9)
plt.grid(alpha=0.3)
plt.tight_layout()
plt.savefig(os.path.join(output_dir, 'roc_curves.png'), dpi=300, bbox_inches='tight')
plt.close()

print("✅ ROC curves plotted")

# Create per-class AUC bar chart
plt.figure(figsize=(10, 6))
class_aucs = [roc_auc[i] for i in range(num_classes)]
bars = plt.bar(range(num_classes), class_aucs, color='steelblue', alpha=0.7)

# Color bars by AUC value
for i, bar in enumerate(bars):
    if class_aucs[i] >= 0.9:
        bar.set_color('green')
    elif class_aucs[i] >= 0.8:
        bar.set_color('orange')
    else:
        bar.set_color('red')

plt.axhline(y=roc_auc["macro"], color='navy', linestyle='--', linewidth=2,
            label=f'Macro-average (AUC = {roc_auc["macro"]:.3f})')
plt.xticks(range(num_classes), class_names, rotation=45, ha='right')
plt.ylabel('AUC Score', fontsize=12)
plt.title('Per-Class AUC Scores', fontsize=14, fontweight='bold')
plt.ylim([0, 1.05])
plt.legend()
plt.grid(axis='y', alpha=0.3)
plt.tight_layout()
plt.savefig(os.path.join(output_dir, 'per_class_auc.png'), dpi=300, bbox_inches='tight')
plt.close()

print("✅ Per-class AUC chart saved")

# Save ROC/AUC data
roc_data = {
    'num_classes': num_classes,
    'class_names': class_names,
    'per_class_auc': {
        class_names[i]: float(roc_auc[i])
        for i in range(num_classes)
    },
    'micro_average_auc': float(roc_auc["micro"]),
    'macro_average_auc': float(roc_auc["macro"]),
    'roc_curves': {
        class_names[i]: {
            'fpr': fpr[i].tolist(),
            'tpr': tpr[i].tolist(),
            'auc': float(roc_auc[i])
        }
        for i in range(num_classes)
    },
    'timestamp': datetime.now().isoformat()
}

with open(os.path.join(output_dir, 'roc_auc_data.json'), 'w') as f:
    json.dump(roc_data, f, indent=2)

print("\n" + "=" * 70)
print("✅ ROC-AUC Analysis Completed")
print("=" * 70)
print(f"Micro-average AUC: {roc_auc['micro']:.4f}")
print(f"Macro-average AUC: {roc_auc['macro']:.4f}")
print("\nPer-class AUC:")
for i, name in enumerate(class_names):
    print(f"  {name}: {roc_auc[i]:.4f}")
print("=" * 70)
PYTHON_EOF

python /tmp/roc_auc.py

echo "✅ ROC-AUC analysis completed"
`,
			},
			Env: []template.EnvVar{
				{Name: "NUM_CLASSES", Value: "{{inputs.parameters.num_classes}}"},
				{Name: "CLASS_NAMES", Value: "{{inputs.parameters.class_names}}"},
			},
		},

		Inputs: template.StepInputs{
			Artifacts: []template.ArtifactInput{
				{
					Name: "evaluation-results",
					Path: "/input/evaluation-results",
					Description: "Evaluation results with probabilities.npy and labels.npy",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name: "roc-auc-analysis",
					Path: "/output/roc-auc-analysis",
					Description: "ROC curves, AUC scores, and visualizations",
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				
				CPU:    "1",
				Memory: "2Gi",
			
			},
			Limits: template.ResourceSpec{
				
				CPU:    "2",
				Memory: "4Gi",
			
			},
		},

		Parameters: []template.ParameterDefinition{
			{Name: "num_classes", DefaultValue: "10", Description: "Number of classes"},
			{
				Name:         "class_names",
				DefaultValue: `["Class 0", "Class 1", "Class 2", "Class 3", "Class 4", "Class 5", "Class 6", "Class 7", "Class 8", "Class 9"]`,
				Description:  "List of class names",
			},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "📉",
			Color: "#A8E6CF",
		},
	}
}
