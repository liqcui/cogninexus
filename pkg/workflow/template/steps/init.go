package steps

import (
	"fmt"
)

// InitAllSteps 初始化并注册所有原子步骤
func InitAllSteps() error {
	// 注册数据处理步骤
	if err := RegisterDataSteps(); err != nil {
		return fmt.Errorf("failed to register data steps: %w", err)
	}

	// 注册基准测试步骤
	if err := RegisterBenchmarkSteps(); err != nil {
		return fmt.Errorf("failed to register benchmark steps: %w", err)
	}

	// 注册训练步骤
	if err := RegisterTrainingSteps(); err != nil {
		return fmt.Errorf("failed to register training steps: %w", err)
	}

	// 注册评估步骤
	if err := RegisterEvaluationSteps(); err != nil {
		return fmt.Errorf("failed to register evaluation steps: %w", err)
	}

	// 注册分析步骤
	if err := RegisterAnalysisSteps(); err != nil {
		return fmt.Errorf("failed to register analysis steps: %w", err)
	}

	// 注册稳定性测试步骤
	if err := RegisterStabilitySteps(); err != nil {
		return fmt.Errorf("failed to register stability steps: %w", err)
	}

	return nil
}

// init 自动初始化所有步骤
func init() {
	if err := InitAllSteps(); err != nil {
		// Log warning but don't panic - allow service to start
		fmt.Printf("Warning: Failed to initialize atomic steps: %v\n", err)
	} else {
		fmt.Println("✅ Atomic steps initialized successfully")
	}
}
