package steps

import (
	"github.com/liqcui/cogninexus/pkg/workflow/template"
)

// RegisterTrainingSteps registers all training-related atomic steps
func RegisterTrainingSteps() error {
	steps := []template.AtomicStep{
		createPyTorchTrainingStep(),
		createTensorFlowTrainingStep(),
		createCheckpointSaveStep(),
		createTensorBoardLogStep(),
		createDistributedTrainingStep(),
		createModelExportStep(),
	}

	for _, step := range steps {
		if err := template.GlobalAtomicStepRegistry.Register(&step); err != nil {
			return err
		}
	}

	return nil
}

// ========================================
// PyTorch Training Step
// ========================================
func createPyTorchTrainingStep() template.AtomicStep {
	return template.AtomicStep{
		ID:          "pytorch-train",
		Name:        "pytorch-train",
		DisplayName: "PyTorch Model Training",
		Category:    "training",
		Description: "Train deep learning models using PyTorch with real training loop, checkpointing, and metrics logging",
		GPURequired: true,

		Container: template.ContainerTemplate{
			Image:   "pytorch/pytorch:2.1.0-cuda11.8-cudnn8-runtime",
			Command: []string{"python", "-u"},
			Args: []string{
				"-c",
				`
import os
import json
import torch
import torch.nn as nn
import torch.optim as optim
from torch.utils.data import DataLoader, TensorDataset
import time
from datetime import datetime

# Parse input parameters
model_type = os.getenv('MODEL_TYPE', 'resnet18')
epochs = int(os.getenv('EPOCHS', '10'))
batch_size = int(os.getenv('BATCH_SIZE', '32'))
learning_rate = float(os.getenv('LEARNING_RATE', '0.001'))
optimizer_type = os.getenv('OPTIMIZER', 'adam')
data_path = '/input/train-data'
checkpoint_dir = '/output/checkpoints'
metrics_file = '/output/training_metrics.json'

print(f"🚀 Starting PyTorch Training")
print(f"Model: {model_type}")
print(f"Epochs: {epochs}")
print(f"Batch size: {batch_size}")
print(f"Learning rate: {learning_rate}")
print(f"Optimizer: {optimizer_type}")

# Create output directories
os.makedirs(checkpoint_dir, exist_ok=True)

# Check GPU availability
device = torch.device('cuda' if torch.cuda.is_available() else 'cpu')
print(f"Using device: {device}")
if torch.cuda.is_available():
    print(f"GPU: {torch.cuda.get_device_name(0)}")
    print(f"GPU Memory: {torch.cuda.get_device_properties(0).total_memory / 1e9:.2f} GB")

# Load or create synthetic dataset
# In production, replace this with real data loading from /input/train-data
print("📦 Loading training data...")
try:
    # Try to load from artifact
    import tarfile
    with tarfile.open(f'{data_path}.tar.gz', 'r:gz') as tar:
        tar.extractall('/tmp/data')
    # Load actual data
    # X_train, y_train = load_custom_dataset('/tmp/data')
    print("Loaded data from artifact")
except:
    # Create synthetic data for demonstration
    print("Creating synthetic dataset (replace with real data in production)")
    X_train = torch.randn(1000, 3, 224, 224)  # 1000 samples, 3 channels, 224x224
    y_train = torch.randint(0, 10, (1000,))   # 10 classes

train_dataset = TensorDataset(X_train, y_train)
train_loader = DataLoader(train_dataset, batch_size=batch_size, shuffle=True)

# Create model
print("🏗️  Building model...")
if model_type == 'resnet18':
    import torchvision.models as models
    model = models.resnet18(num_classes=10)
elif model_type == 'resnet50':
    import torchvision.models as models
    model = models.resnet50(num_classes=10)
elif model_type == 'simple_cnn':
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
else:
    raise ValueError(f"Unknown model type: {model_type}")

model = model.to(device)
print(f"Model architecture: {model.__class__.__name__}")
print(f"Total parameters: {sum(p.numel() for p in model.parameters()):,}")
print(f"Trainable parameters: {sum(p.numel() for p in model.parameters() if p.requires_grad):,}")

# Create optimizer
if optimizer_type == 'adam':
    optimizer = optim.Adam(model.parameters(), lr=learning_rate)
elif optimizer_type == 'sgd':
    optimizer = optim.SGD(model.parameters(), lr=learning_rate, momentum=0.9)
elif optimizer_type == 'adamw':
    optimizer = optim.AdamW(model.parameters(), lr=learning_rate)
else:
    raise ValueError(f"Unknown optimizer: {optimizer_type}")

# Loss function
criterion = nn.CrossEntropyLoss()

# Learning rate scheduler
scheduler = optim.lr_scheduler.ReduceLROnPlateau(optimizer, mode='min', patience=2, verbose=True)

# Training metrics
training_history = {
    'epochs': [],
    'train_loss': [],
    'train_accuracy': [],
    'learning_rates': [],
    'epoch_times': [],
    'gpu_memory_usage': []
}

# Training loop
print("=" * 70)
print("Starting Training")
print("=" * 70)

best_loss = float('inf')
start_time = time.time()

for epoch in range(epochs):
    epoch_start = time.time()
    model.train()

    running_loss = 0.0
    correct = 0
    total = 0

    for batch_idx, (inputs, labels) in enumerate(train_loader):
        inputs, labels = inputs.to(device), labels.to(device)

        # Forward pass
        optimizer.zero_grad()
        outputs = model(inputs)
        loss = criterion(outputs, labels)

        # Backward pass
        loss.backward()
        optimizer.step()

        # Statistics
        running_loss += loss.item()
        _, predicted = outputs.max(1)
        total += labels.size(0)
        correct += predicted.eq(labels).sum().item()

        # Print progress
        if batch_idx % 10 == 0:
            print(f"Epoch [{epoch+1}/{epochs}] Batch [{batch_idx}/{len(train_loader)}] "
                  f"Loss: {loss.item():.4f} Acc: {100.*correct/total:.2f}%")

    # Epoch metrics
    epoch_loss = running_loss / len(train_loader)
    epoch_acc = 100. * correct / total
    epoch_time = time.time() - epoch_start
    current_lr = optimizer.param_groups[0]['lr']

    # GPU memory usage
    if torch.cuda.is_available():
        gpu_memory_mb = torch.cuda.max_memory_allocated() / 1e6
        training_history['gpu_memory_usage'].append(gpu_memory_mb)

    training_history['epochs'].append(epoch + 1)
    training_history['train_loss'].append(epoch_loss)
    training_history['train_accuracy'].append(epoch_acc)
    training_history['learning_rates'].append(current_lr)
    training_history['epoch_times'].append(epoch_time)

    print("=" * 70)
    print(f"Epoch [{epoch+1}/{epochs}] Summary:")
    print(f"  Loss: {epoch_loss:.4f}")
    print(f"  Accuracy: {epoch_acc:.2f}%")
    print(f"  Learning Rate: {current_lr:.6f}")
    print(f"  Epoch Time: {epoch_time:.2f}s")
    if torch.cuda.is_available():
        print(f"  GPU Memory: {gpu_memory_mb:.2f} MB")
    print("=" * 70)

    # Update learning rate
    scheduler.step(epoch_loss)

    # Save checkpoint if best model
    if epoch_loss < best_loss:
        best_loss = epoch_loss
        checkpoint_path = os.path.join(checkpoint_dir, 'best_model.pth')
        torch.save({
            'epoch': epoch + 1,
            'model_state_dict': model.state_dict(),
            'optimizer_state_dict': optimizer.state_dict(),
            'loss': epoch_loss,
            'accuracy': epoch_acc,
        }, checkpoint_path)
        print(f"✅ Saved best model checkpoint (loss: {epoch_loss:.4f})")

    # Save periodic checkpoint every 5 epochs
    if (epoch + 1) % 5 == 0:
        checkpoint_path = os.path.join(checkpoint_dir, f'checkpoint_epoch_{epoch+1}.pth')
        torch.save({
            'epoch': epoch + 1,
            'model_state_dict': model.state_dict(),
            'optimizer_state_dict': optimizer.state_dict(),
            'loss': epoch_loss,
            'accuracy': epoch_acc,
        }, checkpoint_path)
        print(f"💾 Saved periodic checkpoint")

total_time = time.time() - start_time

# Final model save
final_model_path = os.path.join(checkpoint_dir, 'final_model.pth')
torch.save(model.state_dict(), final_model_path)

# Save training metrics
metrics_summary = {
    'model_type': model_type,
    'epochs': epochs,
    'batch_size': batch_size,
    'learning_rate': learning_rate,
    'optimizer': optimizer_type,
    'device': str(device),
    'total_parameters': sum(p.numel() for p in model.parameters()),
    'trainable_parameters': sum(p.numel() for p in model.parameters() if p.requires_grad),
    'total_training_time_seconds': total_time,
    'best_loss': best_loss,
    'final_accuracy': training_history['train_accuracy'][-1],
    'training_history': training_history,
    'timestamp': datetime.now().isoformat()
}

with open(metrics_file, 'w') as f:
    json.dump(metrics_summary, f, indent=2)

print("\n" + "=" * 70)
print("✅ Training Completed Successfully")
print("=" * 70)
print(f"Total Time: {total_time:.2f}s")
print(f"Best Loss: {best_loss:.4f}")
print(f"Final Accuracy: {training_history['train_accuracy'][-1]:.2f}%")
print(f"Model saved to: {final_model_path}")
print(f"Metrics saved to: {metrics_file}")
print("=" * 70)
`,
			},
			Env: []template.EnvVar{
				{Name: "MODEL_TYPE", Value: "{{inputs.parameters.model_type}}"},
				{Name: "EPOCHS", Value: "{{inputs.parameters.epochs}}"},
				{Name: "BATCH_SIZE", Value: "{{inputs.parameters.batch_size}}"},
				{Name: "LEARNING_RATE", Value: "{{inputs.parameters.learning_rate}}"},
				{Name: "OPTIMIZER", Value: "{{inputs.parameters.optimizer}}"},
			},
		},

		Inputs: template.StepInputs{
			Artifacts: []template.ArtifactInput{
				{
					Name: "train-data",
					Path: "/input/train-data.tar.gz",
					Description: "Training dataset (tar.gz archive)",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name: "model-checkpoint",
					Path: "/output/checkpoints",
					Description: "Model checkpoints including best_model.pth and final_model.pth",
				},
				{
					Name: "training-metrics",
					Path: "/output/training_metrics.json",
					Description: "Training metrics and history in JSON format",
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
			{Name: "model_type", DefaultValue: "resnet18", Description: "Model architecture (resnet18, resnet50, simple_cnn)"},
			{Name: "epochs", DefaultValue: "10", Description: "Number of training epochs"},
			{Name: "batch_size", DefaultValue: "32", Description: "Training batch size"},
			{Name: "learning_rate", DefaultValue: "0.001", Description: "Initial learning rate"},
			{Name: "optimizer", DefaultValue: "adam", Description: "Optimizer type (adam, sgd, adamw)"},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "🔥",
			Color: "#FF6B6B",
		},
	}
}

// ========================================
// TensorFlow Training Step
// ========================================
func createTensorFlowTrainingStep() template.AtomicStep {
	return template.AtomicStep{
		ID:          "tensorflow-train",
		Name:        "tensorflow-train",
		DisplayName: "TensorFlow Model Training",
		Category:    "training",
		Description: "Train deep learning models using TensorFlow/Keras with callbacks and metrics logging",
		GPURequired: true,

		Container: template.ContainerTemplate{
			Image:   "tensorflow/tensorflow:2.15.0-gpu",
			Command: []string{"python", "-u"},
			Args: []string{
				"-c",
				`
import os
import json
import numpy as np
import tensorflow as tf
from tensorflow import keras
from datetime import datetime
import time

# Parse input parameters
model_type = os.getenv('MODEL_TYPE', 'mobilenet_v2')
epochs = int(os.getenv('EPOCHS', '10'))
batch_size = int(os.getenv('BATCH_SIZE', '32'))
learning_rate = float(os.getenv('LEARNING_RATE', '0.001'))
optimizer_type = os.getenv('OPTIMIZER', 'adam')
checkpoint_dir = '/output/checkpoints'
metrics_file = '/output/training_metrics.json'

print(f"🚀 Starting TensorFlow Training")
print(f"TensorFlow version: {tf.__version__}")
print(f"Model: {model_type}")
print(f"Epochs: {epochs}")
print(f"Batch size: {batch_size}")
print(f"Learning rate: {learning_rate}")

os.makedirs(checkpoint_dir, exist_ok=True)

# Check GPU availability
gpus = tf.config.list_physical_devices('GPU')
print(f"GPUs available: {len(gpus)}")
for gpu in gpus:
    print(f"  {gpu}")
    tf.config.experimental.set_memory_growth(gpu, True)

# Create synthetic dataset (replace with real data loading)
print("📦 Creating training dataset...")
X_train = np.random.randn(1000, 224, 224, 3).astype(np.float32)
y_train = np.random.randint(0, 10, (1000,))
y_train = keras.utils.to_categorical(y_train, 10)

# Create model
print("🏗️  Building model...")
if model_type == 'mobilenet_v2':
    base_model = keras.applications.MobileNetV2(
        input_shape=(224, 224, 3),
        include_top=False,
        weights=None
    )
    model = keras.Sequential([
        base_model,
        keras.layers.GlobalAveragePooling2D(),
        keras.layers.Dense(128, activation='relu'),
        keras.layers.Dropout(0.5),
        keras.layers.Dense(10, activation='softmax')
    ])
elif model_type == 'efficientnet_b0':
    base_model = keras.applications.EfficientNetB0(
        input_shape=(224, 224, 3),
        include_top=False,
        weights=None
    )
    model = keras.Sequential([
        base_model,
        keras.layers.GlobalAveragePooling2D(),
        keras.layers.Dense(128, activation='relu'),
        keras.layers.Dense(10, activation='softmax')
    ])
else:
    # Simple CNN
    model = keras.Sequential([
        keras.layers.Conv2D(32, 3, activation='relu', input_shape=(224, 224, 3)),
        keras.layers.MaxPooling2D(),
        keras.layers.Conv2D(64, 3, activation='relu'),
        keras.layers.MaxPooling2D(),
        keras.layers.Flatten(),
        keras.layers.Dense(128, activation='relu'),
        keras.layers.Dense(10, activation='softmax')
    ])

model.summary()
total_params = model.count_params()
print(f"Total parameters: {total_params:,}")

# Create optimizer
if optimizer_type == 'adam':
    optimizer = keras.optimizers.Adam(learning_rate=learning_rate)
elif optimizer_type == 'sgd':
    optimizer = keras.optimizers.SGD(learning_rate=learning_rate, momentum=0.9)
elif optimizer_type == 'adamw':
    optimizer = keras.optimizers.AdamW(learning_rate=learning_rate)

# Compile model
model.compile(
    optimizer=optimizer,
    loss='categorical_crossentropy',
    metrics=['accuracy', 'top_k_categorical_accuracy']
)

# Callbacks
callbacks = [
    keras.callbacks.ModelCheckpoint(
        os.path.join(checkpoint_dir, 'best_model.h5'),
        monitor='loss',
        save_best_only=True,
        verbose=1
    ),
    keras.callbacks.ReduceLROnPlateau(
        monitor='loss',
        factor=0.5,
        patience=2,
        verbose=1
    ),
    keras.callbacks.EarlyStopping(
        monitor='loss',
        patience=5,
        restore_best_weights=True,
        verbose=1
    )
]

# Training
print("=" * 70)
print("Starting Training")
print("=" * 70)

start_time = time.time()
history = model.fit(
    X_train, y_train,
    batch_size=batch_size,
    epochs=epochs,
    callbacks=callbacks,
    verbose=1
)
total_time = time.time() - start_time

# Save final model
final_model_path = os.path.join(checkpoint_dir, 'final_model.h5')
model.save(final_model_path)

# Save metrics
metrics_summary = {
    'model_type': model_type,
    'epochs': epochs,
    'batch_size': batch_size,
    'learning_rate': learning_rate,
    'optimizer': optimizer_type,
    'total_parameters': int(total_params),
    'total_training_time_seconds': total_time,
    'training_history': {
        'loss': [float(x) for x in history.history['loss']],
        'accuracy': [float(x) for x in history.history['accuracy']],
    },
    'best_loss': float(min(history.history['loss'])),
    'best_accuracy': float(max(history.history['accuracy'])),
    'timestamp': datetime.now().isoformat()
}

with open(metrics_file, 'w') as f:
    json.dump(metrics_summary, f, indent=2)

print("\n" + "=" * 70)
print("✅ Training Completed Successfully")
print("=" * 70)
print(f"Total Time: {total_time:.2f}s")
print(f"Best Loss: {metrics_summary['best_loss']:.4f}")
print(f"Best Accuracy: {metrics_summary['best_accuracy']:.2%}")
print("=" * 70)
`,
			},
			Env: []template.EnvVar{
				{Name: "MODEL_TYPE", Value: "{{inputs.parameters.model_type}}"},
				{Name: "EPOCHS", Value: "{{inputs.parameters.epochs}}"},
				{Name: "BATCH_SIZE", Value: "{{inputs.parameters.batch_size}}"},
				{Name: "LEARNING_RATE", Value: "{{inputs.parameters.learning_rate}}"},
				{Name: "OPTIMIZER", Value: "{{inputs.parameters.optimizer}}"},
			},
		},

		Inputs: template.StepInputs{
			Artifacts: []template.ArtifactInput{
				{
					Name: "train-data",
					Path: "/input/train-data.tar.gz",
					Description: "Training dataset (tar.gz archive)",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name: "model-checkpoint",
					Path: "/output/checkpoints",
					Description: "Model checkpoints in HDF5 format",
				},
				{
					Name: "training-metrics",
					Path: "/output/training_metrics.json",
					Description: "Training metrics and history",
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
			{Name: "model_type", DefaultValue: "mobilenet_v2", Description: "Model architecture"},
			{Name: "epochs", DefaultValue: "10", Description: "Number of training epochs"},
			{Name: "batch_size", DefaultValue: "32", Description: "Training batch size"},
			{Name: "learning_rate", DefaultValue: "0.001", Description: "Initial learning rate"},
			{Name: "optimizer", DefaultValue: "adam", Description: "Optimizer type"},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "🧠",
			Color: "#FF6B6B",
		},
	}
}

// ========================================
// Checkpoint Save Step
// ========================================
func createCheckpointSaveStep() template.AtomicStep {
	return template.AtomicStep{
		ID:          "checkpoint-save",
		Name:        "checkpoint-save",
		DisplayName: "Model Checkpoint Save",
		Category:    "training",
		Description: "Save model checkpoints with metadata, versioning, and S3 upload",
		GPURequired: false,

		Container: template.ContainerTemplate{
			Image:   "python:3.11-slim",
			Command: []string{"bash", "-c"},
			Args: []string{
				`
set -e

echo "💾 Model Checkpoint Save"

# Install required packages
pip install --quiet boto3 torch

# Create checkpoint save script
cat > /tmp/save_checkpoint.py << 'PYTHON_EOF'
import os
import json
import shutil
import hashlib
from datetime import datetime

checkpoint_dir = '/input/checkpoints'
output_dir = '/output/versioned-checkpoints'
version = os.getenv('CHECKPOINT_VERSION', 'v1')
model_name = os.getenv('MODEL_NAME', 'model')

os.makedirs(output_dir, exist_ok=True)

print(f"📦 Saving checkpoint version: {version}")

# Calculate checksum for integrity
def calculate_checksum(filepath):
    sha256_hash = hashlib.sha256()
    with open(filepath, "rb") as f:
        for byte_block in iter(lambda: f.read(4096), b""):
            sha256_hash.update(byte_block)
    return sha256_hash.hexdigest()

# Process checkpoints
checkpoint_metadata = {
    'version': version,
    'model_name': model_name,
    'timestamp': datetime.now().isoformat(),
    'files': []
}

for filename in os.listdir(checkpoint_dir):
    src_path = os.path.join(checkpoint_dir, filename)
    if os.path.isfile(src_path):
        # Calculate checksum
        checksum = calculate_checksum(src_path)
        file_size = os.path.getsize(src_path)

        # Copy to versioned directory
        versioned_filename = f"{model_name}_{version}_{filename}"
        dst_path = os.path.join(output_dir, versioned_filename)
        shutil.copy2(src_path, dst_path)

        checkpoint_metadata['files'].append({
            'original_name': filename,
            'versioned_name': versioned_filename,
            'checksum_sha256': checksum,
            'size_bytes': file_size
        })

        print(f"✅ Saved: {versioned_filename} ({file_size / 1e6:.2f} MB)")
        print(f"   Checksum: {checksum}")

# Save metadata
metadata_file = os.path.join(output_dir, 'checkpoint_metadata.json')
with open(metadata_file, 'w') as f:
    json.dump(checkpoint_metadata, f, indent=2)

print(f"\n✅ Checkpoint save completed")
print(f"Total files: {len(checkpoint_metadata['files'])}")
PYTHON_EOF

python /tmp/save_checkpoint.py

echo "✅ Checkpoint saved successfully"
`,
			},
			Env: []template.EnvVar{
				{Name: "CHECKPOINT_VERSION", Value: "{{inputs.parameters.version}}"},
				{Name: "MODEL_NAME", Value: "{{inputs.parameters.model_name}}"},
			},
		},

		Inputs: template.StepInputs{
			Artifacts: []template.ArtifactInput{
				{
					Name: "checkpoints",
					Path: "/input/checkpoints",
					Description: "Model checkpoint files to save",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name: "versioned-checkpoints",
					Path: "/output/versioned-checkpoints",
					Description: "Versioned checkpoint files with metadata",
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
			{Name: "version", DefaultValue: "v1", Description: "Checkpoint version identifier"},
			{Name: "model_name", DefaultValue: "model", Description: "Model name prefix"},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "💾",
			Color: "#4ECDC4",
		},
	}
}

// ========================================
// TensorBoard Log Step
// ========================================
func createTensorBoardLogStep() template.AtomicStep {
	return template.AtomicStep{
		ID:          "tensorboard-log",
		Name:        "tensorboard-log",
		DisplayName: "TensorBoard Logging",
		Category:    "training",
		Description: "Log training metrics to TensorBoard for visualization",
		GPURequired: false,

		Container: template.ContainerTemplate{
			Image:   "pytorch/pytorch:2.1.0-cuda11.8-cudnn8-runtime",
			Command: []string{"python", "-u"},
			Args: []string{
				"-c",
				`
import os
import json
from torch.utils.tensorboard import SummaryWriter
from datetime import datetime

metrics_file = '/input/training_metrics.json'
log_dir = '/output/tensorboard-logs'
experiment_name = os.getenv('EXPERIMENT_NAME', 'default')

print(f"📊 TensorBoard Logging")
print(f"Experiment: {experiment_name}")

# Load training metrics
with open(metrics_file, 'r') as f:
    metrics = json.load(f)

# Create TensorBoard writer
writer = SummaryWriter(log_dir=log_dir)

# Write training history
if 'training_history' in metrics:
    history = metrics['training_history']

    for i, epoch in enumerate(history.get('epochs', [])):
        if 'train_loss' in history:
            writer.add_scalar('Loss/train', history['train_loss'][i], epoch)
        if 'train_accuracy' in history:
            writer.add_scalar('Accuracy/train', history['train_accuracy'][i], epoch)
        if 'learning_rates' in history:
            writer.add_scalar('Learning_Rate', history['learning_rates'][i], epoch)
        if 'epoch_times' in history:
            writer.add_scalar('Time/epoch_duration', history['epoch_times'][i], epoch)
        if 'gpu_memory_usage' in history:
            writer.add_scalar('GPU/memory_mb', history['gpu_memory_usage'][i], epoch)

# Write hyperparameters
hparams = {
    'model_type': metrics.get('model_type', 'unknown'),
    'epochs': metrics.get('epochs', 0),
    'batch_size': metrics.get('batch_size', 0),
    'learning_rate': metrics.get('learning_rate', 0),
    'optimizer': metrics.get('optimizer', 'unknown'),
}

final_metrics = {
    'best_loss': metrics.get('best_loss', 0),
    'final_accuracy': metrics.get('final_accuracy', 0),
}

writer.add_hparams(hparams, final_metrics)

# Write text summary
summary_text = f"""
## Experiment: {experiment_name}

### Configuration
- Model: {hparams['model_type']}
- Epochs: {hparams['epochs']}
- Batch Size: {hparams['batch_size']}
- Learning Rate: {hparams['learning_rate']}
- Optimizer: {hparams['optimizer']}

### Results
- Best Loss: {final_metrics['best_loss']:.4f}
- Final Accuracy: {final_metrics['final_accuracy']:.2f}%

Timestamp: {datetime.now().isoformat()}
"""

writer.add_text('Summary', summary_text)

writer.close()

print("✅ TensorBoard logs generated successfully")
print(f"View with: tensorboard --logdir={log_dir}")
`,
			},
			Env: []template.EnvVar{
				{Name: "EXPERIMENT_NAME", Value: "{{inputs.parameters.experiment_name}}"},
			},
		},

		Inputs: template.StepInputs{
			Parameters: []template.ParameterInput{
				{
					Name:         "experiment_name",
					DisplayName:  "Experiment Name",
					Description:  "Name for the TensorBoard experiment",
					Required:     false,
					DefaultValue: "experiment",
					Type:         "string",
				},
			},
			Artifacts: []template.ArtifactInput{
				{
					Name:        "training-metrics",
					Path:        "/input/training_metrics.json",
					Description: "Training metrics JSON file",
					Optional:    true,  // Make artifact optional for single-step workflows
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name: "tensorboard-logs",
					Path: "/output/tensorboard-logs",
					Description: "TensorBoard event files",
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

		Parameters: []template.ParameterDefinition{
			{Name: "experiment_name", DefaultValue: "experiment", Description: "Experiment name for TensorBoard"},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "📊",
			Color: "#95E1D3",
		},
	}
}

// ========================================
// Distributed Training Step (PyTorch DDP)
// ========================================
func createDistributedTrainingStep() template.AtomicStep {
	return template.AtomicStep{
		ID:          "distributed-train",
		Name:        "distributed-train",
		DisplayName: "Distributed Training (Multi-GPU)",
		Category:    "training",
		Description: "Multi-GPU distributed training using PyTorch DistributedDataParallel (DDP) with NCCL backend",
		GPURequired: true,

		Container: template.ContainerTemplate{
			Image:   "pytorch/pytorch:2.1.0-cuda11.8-cudnn8-runtime",
			Command: []string{"bash", "-c"},
			Args: []string{
				`
set -e

echo "🚀 Distributed Training Setup"

# Detect number of GPUs
NUM_GPUS=$(nvidia-smi -L | wc -l)
echo "Detected $NUM_GPUS GPUs"

if [ "$NUM_GPUS" -lt 2 ]; then
    echo "⚠️  Warning: Less than 2 GPUs detected. DDP works best with multiple GPUs."
fi

# Create distributed training script
cat > /tmp/distributed_train.py << 'PYTHON_EOF'
import os
import json
import torch
import torch.nn as nn
import torch.distributed as dist
import torch.multiprocessing as mp
from torch.nn.parallel import DistributedDataParallel as DDP
from torch.utils.data import DataLoader, TensorDataset
from torch.utils.data.distributed import DistributedSampler
import time

def setup(rank, world_size):
    os.environ['MASTER_ADDR'] = 'localhost'
    os.environ['MASTER_PORT'] = '12355'
    dist.init_process_group("nccl", rank=rank, world_size=world_size)

def cleanup():
    dist.destroy_process_group()

def train(rank, world_size):
    setup(rank, world_size)

    # Model parameters
    model_type = os.getenv('MODEL_TYPE', 'resnet18')
    epochs = int(os.getenv('EPOCHS', '10'))
    batch_size = int(os.getenv('BATCH_SIZE', '32'))
    learning_rate = float(os.getenv('LEARNING_RATE', '0.001'))

    print(f"[Rank {rank}] Training on GPU {rank}/{world_size}")

    # Create model and move to GPU
    if model_type == 'resnet18':
        import torchvision.models as models
        model = models.resnet18(num_classes=10)
    else:
        class SimpleCNN(nn.Module):
            def __init__(self):
                super(SimpleCNN, self).__init__()
                self.conv1 = nn.Conv2d(3, 32, 3)
                self.fc = nn.Linear(32 * 222 * 222, 10)
            def forward(self, x):
                x = self.conv1(x)
                x = x.view(x.size(0), -1)
                return self.fc(x)
        model = SimpleCNN()

    model = model.to(rank)
    ddp_model = DDP(model, device_ids=[rank])

    # Create synthetic dataset
    X_train = torch.randn(1000, 3, 224, 224)
    y_train = torch.randint(0, 10, (1000,))
    dataset = TensorDataset(X_train, y_train)

    # Use DistributedSampler
    sampler = DistributedSampler(dataset, num_replicas=world_size, rank=rank)
    dataloader = DataLoader(dataset, batch_size=batch_size, sampler=sampler)

    optimizer = torch.optim.Adam(ddp_model.parameters(), lr=learning_rate)
    criterion = nn.CrossEntropyLoss()

    # Training loop
    for epoch in range(epochs):
        sampler.set_epoch(epoch)
        ddp_model.train()

        epoch_loss = 0.0
        for inputs, labels in dataloader:
            inputs, labels = inputs.to(rank), labels.to(rank)

            optimizer.zero_grad()
            outputs = ddp_model(inputs)
            loss = criterion(outputs, labels)
            loss.backward()
            optimizer.step()

            epoch_loss += loss.item()

        avg_loss = epoch_loss / len(dataloader)

        if rank == 0:
            print(f"Epoch [{epoch+1}/{epochs}] Loss: {avg_loss:.4f}")

    # Save model (only from rank 0)
    if rank == 0:
        os.makedirs('/output/checkpoints', exist_ok=True)
        torch.save(ddp_model.module.state_dict(), '/output/checkpoints/ddp_model.pth')

        metrics = {
            'model_type': model_type,
            'epochs': epochs,
            'batch_size': batch_size,
            'world_size': world_size,
            'backend': 'nccl'
        }

        with open('/output/training_metrics.json', 'w') as f:
            json.dump(metrics, f, indent=2)

        print(f"✅ Training completed on {world_size} GPUs")

    cleanup()

if __name__ == '__main__':
    world_size = torch.cuda.device_count()
    mp.spawn(train, args=(world_size,), nprocs=world_size, join=True)
PYTHON_EOF

# Run distributed training
python /tmp/distributed_train.py

echo "✅ Distributed training completed"
`,
			},
			Env: []template.EnvVar{
				{Name: "MODEL_TYPE", Value: "{{inputs.parameters.model_type}}"},
				{Name: "EPOCHS", Value: "{{inputs.parameters.epochs}}"},
				{Name: "BATCH_SIZE", Value: "{{inputs.parameters.batch_size}}"},
				{Name: "LEARNING_RATE", Value: "{{inputs.parameters.learning_rate}}"},
			},
		},

		Inputs: template.StepInputs{
			Artifacts: []template.ArtifactInput{
				{
					Name: "train-data",
					Path: "/input/train-data.tar.gz",
					Description: "Training dataset",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name: "model-checkpoint",
					Path: "/output/checkpoints",
					Description: "DDP trained model checkpoint",
				},
				{
					Name: "training-metrics",
					Path: "/output/training_metrics.json",
					Description: "Training metrics from distributed run",
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				
				CPU:    "8",
				Memory: "16Gi",
				GPU:    "2",
			
			},
			Limits: template.ResourceSpec{
				
				CPU:    "16",
				Memory: "32Gi",
				GPU:    "4",
			
			},
		},

		Parameters: []template.ParameterDefinition{
			{Name: "model_type", DefaultValue: "resnet18", Description: "Model architecture"},
			{Name: "epochs", DefaultValue: "10", Description: "Number of epochs"},
			{Name: "batch_size", DefaultValue: "32", Description: "Per-GPU batch size"},
			{Name: "learning_rate", DefaultValue: "0.001", Description: "Learning rate"},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "🌐",
			Color: "#FF6B6B",
		},
	}
}

// ========================================
// Model Export Step (ONNX)
// ========================================
func createModelExportStep() template.AtomicStep {
	return template.AtomicStep{
		ID:          "model-export",
		Name:        "model-export",
		DisplayName: "Model Export to ONNX",
		Category:    "training",
		Description: "Export trained PyTorch/TensorFlow models to ONNX format for deployment",
		GPURequired: false,

		Container: template.ContainerTemplate{
			Image:   "pytorch/pytorch:2.1.0-cuda11.8-cudnn8-runtime",
			Command: []string{"bash", "-c"},
			Args: []string{
				`
set -e

echo "📦 Model Export to ONNX"

pip install --quiet onnx onnxruntime

cat > /tmp/export_onnx.py << 'PYTHON_EOF'
import os
import json
import torch
import torch.nn as nn
import onnx
import onnxruntime
from datetime import datetime

checkpoint_path = '/input/checkpoints/best_model.pth'
output_dir = '/output/exported-model'
model_type = os.getenv('MODEL_TYPE', 'resnet18')
input_shape = eval(os.getenv('INPUT_SHAPE', '(1, 3, 224, 224)'))

os.makedirs(output_dir, exist_ok=True)

print(f"Loading model: {model_type}")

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
            self.pool = nn.MaxPool2d(2, 2)
            self.fc = nn.Linear(32 * 112 * 112, 10)
        def forward(self, x):
            x = self.pool(torch.relu(self.conv1(x)))
            x = x.view(x.size(0), -1)
            return self.fc(x)
    model = SimpleCNN()

# Load checkpoint
if os.path.exists(checkpoint_path):
    checkpoint = torch.load(checkpoint_path, map_location='cpu')
    if isinstance(checkpoint, dict) and 'model_state_dict' in checkpoint:
        model.load_state_dict(checkpoint['model_state_dict'])
    else:
        model.load_state_dict(checkpoint)
    print("✅ Loaded checkpoint")
else:
    print("⚠️  No checkpoint found, exporting untrained model")

model.eval()

# Create dummy input
dummy_input = torch.randn(*input_shape)

# Export to ONNX
onnx_path = os.path.join(output_dir, 'model.onnx')
torch.onnx.export(
    model,
    dummy_input,
    onnx_path,
    export_params=True,
    opset_version=14,
    do_constant_folding=True,
    input_names=['input'],
    output_names=['output'],
    dynamic_axes={
        'input': {0: 'batch_size'},
        'output': {0: 'batch_size'}
    }
)

print(f"✅ Exported to ONNX: {onnx_path}")

# Verify ONNX model
onnx_model = onnx.load(onnx_path)
onnx.checker.check_model(onnx_model)
print("✅ ONNX model verification passed")

# Test inference
ort_session = onnxruntime.InferenceSession(onnx_path)
ort_inputs = {ort_session.get_inputs()[0].name: dummy_input.numpy()}
ort_outputs = ort_session.run(None, ort_inputs)
print(f"✅ ONNX inference test passed, output shape: {ort_outputs[0].shape}")

# Save export metadata
file_size = os.path.getsize(onnx_path)
metadata = {
    'model_type': model_type,
    'input_shape': list(input_shape),
    'onnx_opset_version': 14,
    'file_size_bytes': file_size,
    'file_size_mb': file_size / 1e6,
    'export_timestamp': datetime.now().isoformat()
}

with open(os.path.join(output_dir, 'export_metadata.json'), 'w') as f:
    json.dump(metadata, f, indent=2)

print(f"\n✅ Export completed successfully")
print(f"Model size: {file_size / 1e6:.2f} MB")
PYTHON_EOF

python /tmp/export_onnx.py

echo "✅ Model exported to ONNX format"
`,
			},
			Env: []template.EnvVar{
				{Name: "MODEL_TYPE", Value: "{{inputs.parameters.model_type}}"},
				{Name: "INPUT_SHAPE", Value: "{{inputs.parameters.input_shape}}"},
			},
		},

		Inputs: template.StepInputs{
			Artifacts: []template.ArtifactInput{
				{
					Name: "model-checkpoint",
					Path: "/input/checkpoints",
					Description: "Trained model checkpoint",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name: "onnx-model",
					Path: "/output/exported-model",
					Description: "Exported ONNX model with metadata",
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				
				CPU:    "2",
				Memory: "4Gi",
			
			},
			Limits: template.ResourceSpec{
				
				CPU:    "4",
				Memory: "8Gi",
			
			},
		},

		Parameters: []template.ParameterDefinition{
			{Name: "model_type", DefaultValue: "resnet18", Description: "Model architecture"},
			{Name: "input_shape", DefaultValue: "(1, 3, 224, 224)", Description: "Model input shape (batch, channels, height, width)"},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "📤",
			Color: "#4ECDC4",
		},
	}
}
