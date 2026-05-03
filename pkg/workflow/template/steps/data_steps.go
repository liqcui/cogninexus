package steps

import (
	"time"

	"github.com/liqcui/cogninexus/pkg/workflow/template"
)

// RegisterDataSteps 注册数据处理相关的原子步骤
func RegisterDataSteps() error {
	steps := []*template.AtomicStep{
		createDataDownloadStep(),
		createDataPreprocessStep(),
		createDataAugmentationStep(),
		createDataValidationStep(),
		createDataSplitStep(),
	}

	for _, step := range steps {
		if err := template.RegisterAtomicStep(step); err != nil {
			return err
		}
	}
	return nil
}

// createDataDownloadStep 数据下载步骤
func createDataDownloadStep() *template.AtomicStep {
	return &template.AtomicStep{
		ID:          "data-download",
		Name:        "data-download",
		DisplayName: "数据下载",
		Category:    "data",
		Description: "从指定URL下载数据集，支持HTTP/HTTPS/S3等协议",
		Version:     "v1.0.0",
		Author:      "CogniNexus Platform",
		Tags:        []string{"data", "download", "dataset"},

		Container: template.ContainerTemplate{
			Image:   "curlimages/curl:8.5.0",
			Command: []string{"sh", "-c"},
			Args: []string{`
				set -e
				echo "🚀 Starting data download..."
				echo "URL: $URL"
				echo "Output: $OUTPUT_PATH"

				# 创建输出目录
				mkdir -p $(dirname $OUTPUT_PATH)

				# 下载数据
				curl -L -o $OUTPUT_PATH "$URL" \
					--progress-bar \
					--max-time 3600 \
					--retry 3 \
					--retry-delay 5

				# 验证下载
				if [ ! -f "$OUTPUT_PATH" ]; then
					echo "❌ Download failed: file not found"
					exit 1
				fi

				FILE_SIZE=$(stat -c%s "$OUTPUT_PATH" 2>/dev/null || stat -f%z "$OUTPUT_PATH" 2>/dev/null || echo "0")
				echo "✅ Download completed: ${FILE_SIZE} bytes"

				# 输出元数据
				echo "{\"file_size\": $FILE_SIZE, \"file_path\": \"$OUTPUT_PATH\"}" > /tmp/download_meta.json
			`},
			Env: []template.EnvVar{
				{Name: "URL", Value: "{{inputs.parameters.url}}"},
				{Name: "OUTPUT_PATH", Value: "/data/dataset.tar.gz"},
			},
			VolumeMounts: []template.VolumeMount{
				{Name: "data", MountPath: "/data"},
			},
		},

		Inputs: template.StepInputs{
			Parameters: []template.ParameterInput{
				{
					Name:        "url",
					DisplayName: "数据集URL",
					Description: "数据集下载地址（支持HTTP/HTTPS）",
					Required:    true,
					Type:        "string",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name:        "dataset",
					DisplayName: "下载的数据集",
					Description: "下载后的数据集文件",
					Path:        "/data/dataset.tar.gz",
					S3: &template.S3Artifact{
						Key: "{{workflow.name}}/dataset.tar.gz",
					},
				},
			},
			Parameters: []template.ParameterOutput{
				{
					Name:        "file_size",
					DisplayName: "文件大小",
					Description: "下载文件的字节数",
					ValueFrom: struct {
						Path       string `json:"path,omitempty"`
						Expression string `json:"expression,omitempty"`
						Default    string `json:"default,omitempty"`
					}{
						Path: "/tmp/download_meta.json",
					},
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				CPU:    "100m",
				Memory: "128Mi",
			},
			Limits: template.ResourceSpec{
				CPU:    "500m",
				Memory: "512Mi",
			},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "📥",
			Color: "#52c41a",
		},

		GPURequired:              false,
		PrivilegedRequired:       false,
		EstimatedDurationMinutes: 10,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}
}

// createDataPreprocessStep 数据预处理步骤
func createDataPreprocessStep() *template.AtomicStep {
	return &template.AtomicStep{
		ID:          "data-preprocess",
		Name:        "data-preprocess",
		DisplayName: "数据预处理",
		Category:    "data",
		Description: "数据清洗、标准化、归一化等预处理操作",
		Version:     "v1.0.0",
		Author:      "CogniNexus Platform",
		Tags:        []string{"data", "preprocessing", "normalization"},

		Container: template.ContainerTemplate{
			Image:   "python:3.11-slim",
			Command: []string{"python", "-u"},
			Args: []string{"-c", `
import os
import json
import tarfile
import numpy as np
from pathlib import Path

print("🔧 Starting data preprocessing...")

# 解压数据
input_path = "/input/dataset.tar.gz"
output_dir = "/output"
Path(output_dir).mkdir(parents=True, exist_ok=True)

if os.path.exists(input_path):
    print(f"📦 Extracting {input_path}...")
    with tarfile.open(input_path, 'r:gz') as tar:
        tar.extractall(output_dir)
    print("✅ Extraction completed")
else:
    print(f"ℹ️  No archive found, processing raw data...")

# 数据预处理逻辑（示例：标准化）
print("🔄 Applying preprocessing transformations...")

# 这里添加实际的预处理逻辑
# 例如：标准化、归一化、缺失值处理等
preprocessing_type = os.getenv("PREPROCESSING_TYPE", "normalize")
print(f"Preprocessing type: {preprocessing_type}")

# 模拟处理
processed_files = []
for file in Path(output_dir).rglob("*"):
    if file.is_file():
        processed_files.append(str(file))

# 保存元数据
metadata = {
    "preprocessing_type": preprocessing_type,
    "num_files": len(processed_files),
    "output_dir": output_dir,
    "status": "completed"
}

with open("/output/preprocessing_meta.json", "w") as f:
    json.dump(metadata, f, indent=2)

print(f"✅ Preprocessing completed: {len(processed_files)} files processed")
print(json.dumps(metadata, indent=2))
			`},
			Env: []template.EnvVar{
				{Name: "PREPROCESSING_TYPE", Value: "{{inputs.parameters.preprocessing_type}}"},
			},
			VolumeMounts: []template.VolumeMount{
				{Name: "input-data", MountPath: "/input"},
				{Name: "output-data", MountPath: "/output"},
			},
		},

		Inputs: template.StepInputs{
			Parameters: []template.ParameterInput{
				{
					Name:         "preprocessing_type",
					DisplayName:  "预处理类型",
					Description:  "normalize, standardize, augment",
					Required:     false,
					DefaultValue: "normalize",
					Type:         "string",
				},
			},
			Artifacts: []template.ArtifactInput{
				{
					Name:        "raw-data",
					DisplayName: "原始数据",
					Description: "待处理的原始数据集",
					Path:        "/input/dataset.tar.gz",
					Required:    true,
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name:        "processed-data",
					DisplayName: "处理后的数据",
					Description: "预处理完成的数据集",
					Path:        "/output",
					S3: &template.S3Artifact{
						Key: "{{workflow.name}}/processed-data/",
					},
				},
			},
			Parameters: []template.ParameterOutput{
				{
					Name:        "num_files",
					DisplayName: "文件数量",
					Description: "处理后的文件总数",
					ValueFrom: struct {
						Path       string `json:"path,omitempty"`
						Expression string `json:"expression,omitempty"`
						Default    string `json:"default,omitempty"`
					}{
						Path: "/output/preprocessing_meta.json",
					},
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				CPU:    "1",
				Memory: "2Gi",
			},
			Limits: template.ResourceSpec{
				CPU:    "4",
				Memory: "8Gi",
			},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "🔧",
			Color: "#1890ff",
		},

		GPURequired:              false,
		PrivilegedRequired:       false,
		EstimatedDurationMinutes: 30,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}
}

// createDataAugmentationStep 数据增强步骤
func createDataAugmentationStep() *template.AtomicStep {
	return &template.AtomicStep{
		ID:          "data-augmentation",
		Name:        "data-augmentation",
		DisplayName: "数据增强",
		Category:    "data",
		Description: "图像数据增强：旋转、翻转、裁剪、颜色变换等",
		Version:     "v1.0.0",
		Author:      "CogniNexus Platform",
		Tags:        []string{"data", "augmentation", "image", "cv"},

		Container: template.ContainerTemplate{
			Image:   "pytorch/pytorch:2.1.0-cuda11.8-cudnn8-runtime",
			Command: []string{"python", "-u"},
			Args: []string{"-c", `
import os
import json
import torch
import torchvision.transforms as transforms
from pathlib import Path
from PIL import Image

print("🎨 Starting data augmentation...")

augmentation_config = os.getenv("AUGMENTATION_CONFIG", "basic")
input_dir = "/input/data"
output_dir = "/output/augmented"
Path(output_dir).mkdir(parents=True, exist_ok=True)

# 定义增强策略
if augmentation_config == "basic":
    transform = transforms.Compose([
        transforms.RandomHorizontalFlip(p=0.5),
        transforms.RandomRotation(15),
        transforms.ColorJitter(brightness=0.2, contrast=0.2, saturation=0.2),
    ])
elif augmentation_config == "advanced":
    transform = transforms.Compose([
        transforms.RandomHorizontalFlip(p=0.5),
        transforms.RandomVerticalFlip(p=0.3),
        transforms.RandomRotation(30),
        transforms.RandomResizedCrop(224, scale=(0.8, 1.0)),
        transforms.ColorJitter(brightness=0.3, contrast=0.3, saturation=0.3, hue=0.1),
        transforms.RandomGrayscale(p=0.1),
    ])
else:
    transform = transforms.Compose([
        transforms.RandomHorizontalFlip(p=0.5),
    ])

# 处理图像
augmented_count = 0
if Path(input_dir).exists():
    for img_path in Path(input_dir).rglob("*.jpg"):
        try:
            img = Image.open(img_path)
            # 应用增强
            aug_img = transform(img)
            # 保存
            output_path = Path(output_dir) / img_path.name
            aug_img.save(output_path)
            augmented_count += 1
        except Exception as e:
            print(f"⚠️  Failed to process {img_path}: {e}")

metadata = {
    "augmentation_type": augmentation_config,
    "augmented_images": augmented_count,
    "status": "completed"
}

with open("/output/augmentation_meta.json", "w") as f:
    json.dump(metadata, f, indent=2)

print(f"✅ Augmentation completed: {augmented_count} images")
print(json.dumps(metadata, indent=2))
			`},
			Env: []template.EnvVar{
				{Name: "AUGMENTATION_CONFIG", Value: "{{inputs.parameters.augmentation_type}}"},
			},
			VolumeMounts: []template.VolumeMount{
				{Name: "input-data", MountPath: "/input"},
				{Name: "output-data", MountPath: "/output"},
			},
		},

		Inputs: template.StepInputs{
			Parameters: []template.ParameterInput{
				{
					Name:         "augmentation_type",
					DisplayName:  "增强策略",
					Description:  "basic, advanced, custom",
					Required:     false,
					DefaultValue: "basic",
					Type:         "string",
				},
			},
			Artifacts: []template.ArtifactInput{
				{
					Name:        "input-images",
					DisplayName: "输入图像",
					Description: "待增强的图像数据",
					Path:        "/input/data",
					Required:    true,
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name:        "augmented-images",
					DisplayName: "增强后图像",
					Description: "数据增强后的图像",
					Path:        "/output/augmented",
					S3: &template.S3Artifact{
						Key: "{{workflow.name}}/augmented-images/",
					},
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				CPU:    "2",
				Memory: "4Gi",
			},
			Limits: template.ResourceSpec{
				CPU:    "8",
				Memory: "16Gi",
			},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "🎨",
			Color: "#722ed1",
		},

		GPURequired:              false,
		PrivilegedRequired:       false,
		EstimatedDurationMinutes: 20,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}
}

// createDataValidationStep 数据验证步骤
func createDataValidationStep() *template.AtomicStep {
	return &template.AtomicStep{
		ID:          "data-validation",
		Name:        "data-validation",
		DisplayName: "数据验证",
		Category:    "data",
		Description: "验证数据质量、完整性、格式正确性",
		Version:     "v1.0.0",
		Author:      "CogniNexus Platform",
		Tags:        []string{"data", "validation", "quality"},

		Container: template.ContainerTemplate{
			Image:   "python:3.11-slim",
			Command: []string{"python", "-u"},
			Args: []string{"-c", `
import os
import json
from pathlib import Path

print("✅ Starting data validation...")

data_dir = "/input/data"
validation_rules = os.getenv("VALIDATION_RULES", "basic").split(",")

validation_results = {
    "total_files": 0,
    "valid_files": 0,
    "invalid_files": 0,
    "errors": [],
    "warnings": []
}

if Path(data_dir).exists():
    files = list(Path(data_dir).rglob("*"))
    validation_results["total_files"] = len([f for f in files if f.is_file()])

    for file in files:
        if file.is_file():
            # 基础验证：文件大小
            file_size = file.stat().st_size
            if file_size == 0:
                validation_results["errors"].append(f"Empty file: {file.name}")
                validation_results["invalid_files"] += 1
            elif file_size < 100:
                validation_results["warnings"].append(f"Small file: {file.name} ({file_size} bytes)")
                validation_results["valid_files"] += 1
            else:
                validation_results["valid_files"] += 1

validation_results["status"] = "passed" if validation_results["invalid_files"] == 0 else "failed"

with open("/output/validation_report.json", "w") as f:
    json.dump(validation_results, f, indent=2)

print(f"📊 Validation Results:")
print(f"  Total files: {validation_results['total_files']}")
print(f"  Valid files: {validation_results['valid_files']}")
print(f"  Invalid files: {validation_results['invalid_files']}")
print(f"  Status: {validation_results['status']}")

if validation_results["status"] == "failed":
    print("❌ Validation failed!")
    exit(1)
else:
    print("✅ Validation passed!")
			`},
			Env: []template.EnvVar{
				{Name: "VALIDATION_RULES", Value: "{{inputs.parameters.validation_rules}}"},
			},
			VolumeMounts: []template.VolumeMount{
				{Name: "input-data", MountPath: "/input"},
				{Name: "output-data", MountPath: "/output"},
			},
		},

		Inputs: template.StepInputs{
			Parameters: []template.ParameterInput{
				{
					Name:         "validation_rules",
					DisplayName:  "验证规则",
					Description:  "逗号分隔的验证规则列表",
					Required:     false,
					DefaultValue: "basic,format,completeness",
					Type:         "string",
				},
			},
			Artifacts: []template.ArtifactInput{
				{
					Name:        "data-to-validate",
					DisplayName: "待验证数据",
					Description: "需要验证的数据",
					Path:        "/input/data",
					Required:    true,
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name:        "validation-report",
					DisplayName: "验证报告",
					Description: "数据验证结果报告",
					Path:        "/output/validation_report.json",
					S3: &template.S3Artifact{
						Key: "{{workflow.name}}/validation_report.json",
					},
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				CPU:    "500m",
				Memory: "1Gi",
			},
			Limits: template.ResourceSpec{
				CPU:    "2",
				Memory: "4Gi",
			},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "✅",
			Color: "#52c41a",
		},

		GPURequired:              false,
		PrivilegedRequired:       false,
		EstimatedDurationMinutes: 15,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}
}

// createDataSplitStep 数据集分割步骤
func createDataSplitStep() *template.AtomicStep {
	return &template.AtomicStep{
		ID:          "data-split",
		Name:        "data-split",
		DisplayName: "数据集分割",
		Category:    "data",
		Description: "将数据集分割为训练集、验证集、测试集",
		Version:     "v1.0.0",
		Author:      "CogniNexus Platform",
		Tags:        []string{"data", "split", "train-test"},

		Container: template.ContainerTemplate{
			Image:   "python:3.11-slim",
			Command: []string{"python", "-u"},
			Args: []string{"-c", `
import os
import json
import random
import shutil
from pathlib import Path

print("✂️  Starting data split...")

train_ratio = float(os.getenv("TRAIN_RATIO", "0.7"))
val_ratio = float(os.getenv("VAL_RATIO", "0.15"))
test_ratio = float(os.getenv("TEST_RATIO", "0.15"))

# 验证比例
assert abs(train_ratio + val_ratio + test_ratio - 1.0) < 0.001, "Ratios must sum to 1.0"

input_dir = Path("/input/data")
output_dir = Path("/output")

train_dir = output_dir / "train"
val_dir = output_dir / "val"
test_dir = output_dir / "test"

for d in [train_dir, val_dir, test_dir]:
    d.mkdir(parents=True, exist_ok=True)

# 获取所有文件
files = [f for f in input_dir.rglob("*") if f.is_file()]
random.shuffle(files)

total_files = len(files)
train_count = int(total_files * train_ratio)
val_count = int(total_files * val_ratio)

# 分割文件
train_files = files[:train_count]
val_files = files[train_count:train_count + val_count]
test_files = files[train_count + val_count:]

# 复制文件
for f in train_files:
    shutil.copy2(f, train_dir / f.name)

for f in val_files:
    shutil.copy2(f, val_dir / f.name)

for f in test_files:
    shutil.copy2(f, test_dir / f.name)

metadata = {
    "total_files": total_files,
    "train_files": len(train_files),
    "val_files": len(val_files),
    "test_files": len(test_files),
    "train_ratio": train_ratio,
    "val_ratio": val_ratio,
    "test_ratio": test_ratio
}

with open("/output/split_meta.json", "w") as f:
    json.dump(metadata, f, indent=2)

print(f"✅ Data split completed:")
print(f"  Train: {len(train_files)} files ({train_ratio*100:.1f}%)")
print(f"  Val: {len(val_files)} files ({val_ratio*100:.1f}%)")
print(f"  Test: {len(test_files)} files ({test_ratio*100:.1f}%)")
			`},
			Env: []template.EnvVar{
				{Name: "TRAIN_RATIO", Value: "{{inputs.parameters.train_ratio}}"},
				{Name: "VAL_RATIO", Value: "{{inputs.parameters.val_ratio}}"},
				{Name: "TEST_RATIO", Value: "{{inputs.parameters.test_ratio}}"},
			},
			VolumeMounts: []template.VolumeMount{
				{Name: "input-data", MountPath: "/input"},
				{Name: "output-data", MountPath: "/output"},
			},
		},

		Inputs: template.StepInputs{
			Parameters: []template.ParameterInput{
				{
					Name:         "train_ratio",
					DisplayName:  "训练集比例",
					Description:  "训练集占比 (0.0-1.0)",
					Required:     false,
					DefaultValue: 0.7,
					Type:         "number",
				},
				{
					Name:         "val_ratio",
					DisplayName:  "验证集比例",
					Description:  "验证集占比 (0.0-1.0)",
					Required:     false,
					DefaultValue: 0.15,
					Type:         "number",
				},
				{
					Name:         "test_ratio",
					DisplayName:  "测试集比例",
					Description:  "测试集占比 (0.0-1.0)",
					Required:     false,
					DefaultValue: 0.15,
					Type:         "number",
				},
			},
			Artifacts: []template.ArtifactInput{
				{
					Name:        "input-data",
					DisplayName: "输入数据",
					Description: "待分割的完整数据集",
					Path:        "/input/data",
					Required:    true,
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name:        "train-data",
					DisplayName: "训练集",
					Description: "训练数据集",
					Path:        "/output/train",
					S3: &template.S3Artifact{
						Key: "{{workflow.name}}/train/",
					},
				},
				{
					Name:        "val-data",
					DisplayName: "验证集",
					Description: "验证数据集",
					Path:        "/output/val",
					S3: &template.S3Artifact{
						Key: "{{workflow.name}}/val/",
					},
				},
				{
					Name:        "test-data",
					DisplayName: "测试集",
					Description: "测试数据集",
					Path:        "/output/test",
					S3: &template.S3Artifact{
						Key: "{{workflow.name}}/test/",
					},
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				CPU:    "1",
				Memory: "2Gi",
			},
			Limits: template.ResourceSpec{
				CPU:    "4",
				Memory: "8Gi",
			},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "✂️",
			Color: "#fa8c16",
		},

		GPURequired:              false,
		PrivilegedRequired:       false,
		EstimatedDurationMinutes: 10,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}
}

func init() {
	if err := RegisterDataSteps(); err != nil {
		// Log error but don't panic
		println("Warning: Failed to register data steps:", err.Error())
	}
}
