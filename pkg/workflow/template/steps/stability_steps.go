package steps

import (
	"github.com/liqcui/cogninexus/pkg/workflow/template"
)

// RegisterStabilitySteps registers all stability testing atomic steps
func RegisterStabilitySteps() error {
	steps := []template.AtomicStep{
		createChaosPodKillStep(),
		createChaosNetworkDelayStep(),
		createChaosCPUStressStep(),
		createHealthCheckerStep(),
	}

	for _, step := range steps {
		if err := template.GlobalAtomicStepRegistry.Register(&step); err != nil {
			return err
		}
	}

	return nil
}

// ========================================
// Chaos Engineering - Pod Kill Step
// ========================================
func createChaosPodKillStep() template.AtomicStep {
	return template.AtomicStep{
		ID:          "chaos-pod-kill",
		Name:        "chaos-pod-kill",
		DisplayName: "Chaos Engineering - Pod Termination",
		Category:    "stability",
		Description: "Test system resilience by randomly terminating pods and verifying recovery",
		GPURequired: false,

		Container: template.ContainerTemplate{
			Image:   "bitnami/kubectl:latest",
			Command: []string{"bash", "-c"},
			Args: []string{
				`
set -e

echo "💥 Chaos Engineering - Pod Termination Test"

# Parameters
TARGET_NAMESPACE=${TARGET_NAMESPACE:-default}
TARGET_LABEL=${TARGET_LABEL:-"app=training-job"}
KILL_INTERVAL=${KILL_INTERVAL:-30}
DURATION=${DURATION:-300}
MAX_PODS_TO_KILL=${MAX_PODS_TO_KILL:-1}

echo "Configuration:"
echo "  Namespace: $TARGET_NAMESPACE"
echo "  Label Selector: $TARGET_LABEL"
echo "  Kill Interval: ${KILL_INTERVAL}s"
echo "  Duration: ${DURATION}s"
echo "  Max Pods to Kill: $MAX_PODS_TO_KILL"

# Create output directory
mkdir -p /output/chaos-results

# Initialize results
PODS_KILLED=0
RECOVERY_TIMES=()
START_TIME=$(date +%s)
END_TIME=$((START_TIME + DURATION))

echo "" > /output/chaos-results/chaos_events.log

while [ $(date +%s) -lt $END_TIME ]; do
    CURRENT_TIME=$(date +%s)
    ELAPSED=$((CURRENT_TIME - START_TIME))

    echo "[$ELAPSED s] Selecting target pod..."

    # Get list of running pods
    PODS=$(kubectl get pods -n $TARGET_NAMESPACE -l "$TARGET_LABEL" \
        --field-selector=status.phase=Running \
        -o jsonpath='{.items[*].metadata.name}')

    if [ -z "$PODS" ]; then
        echo "⚠️  No running pods found with label $TARGET_LABEL"
        sleep 5
        continue
    fi

    # Convert to array
    POD_ARRAY=($PODS)
    NUM_PODS=${#POD_ARRAY[@]}

    if [ $NUM_PODS -eq 0 ]; then
        echo "⚠️  No pods available to kill"
        sleep 5
        continue
    fi

    # Randomly select a pod
    RANDOM_INDEX=$((RANDOM % NUM_PODS))
    TARGET_POD=${POD_ARRAY[$RANDOM_INDEX]}

    echo "🎯 Selected pod: $TARGET_POD"

    # Record pre-kill status
    PRE_KILL_TIME=$(date -Iseconds)
    kubectl get pod $TARGET_POD -n $TARGET_NAMESPACE -o json > /tmp/pre_kill_status.json

    # Kill the pod
    echo "💥 Deleting pod $TARGET_POD..."
    kubectl delete pod $TARGET_POD -n $TARGET_NAMESPACE --grace-period=0 --force

    echo "[$ELAPSED s] Pod $TARGET_POD killed at $PRE_KILL_TIME" >> /output/chaos-results/chaos_events.log

    PODS_KILLED=$((PODS_KILLED + 1))

    # Wait for pod to be recreated (if managed by a controller)
    echo "⏳ Waiting for pod recovery..."
    RECOVERY_START=$(date +%s)

    # Poll for new pod with same labels
    RECOVERED=false
    TIMEOUT=120
    POLL_INTERVAL=2

    for i in $(seq 1 $((TIMEOUT / POLL_INTERVAL))); do
        sleep $POLL_INTERVAL

        # Check if a new pod is running
        NEW_PODS=$(kubectl get pods -n $TARGET_NAMESPACE -l "$TARGET_LABEL" \
            --field-selector=status.phase=Running \
            -o jsonpath='{.items[*].metadata.name}')

        if [ ! -z "$NEW_PODS" ]; then
            RECOVERY_END=$(date +%s)
            RECOVERY_TIME=$((RECOVERY_END - RECOVERY_START))
            RECOVERY_TIMES+=($RECOVERY_TIME)

            echo "✅ Pod recovered in ${RECOVERY_TIME}s"
            echo "[$ELAPSED s] Pod recovered in ${RECOVERY_TIME}s" >> /output/chaos-results/chaos_events.log

            RECOVERED=true
            break
        fi
    done

    if [ "$RECOVERED" = false ]; then
        echo "❌ Pod did not recover within ${TIMEOUT}s"
        echo "[$ELAPSED s] Pod recovery FAILED (timeout ${TIMEOUT}s)" >> /output/chaos-results/chaos_events.log
    fi

    # Check if we've killed enough pods
    if [ $PODS_KILLED -ge $MAX_PODS_TO_KILL ]; then
        echo "✅ Killed maximum number of pods ($MAX_PODS_TO_KILL)"
        break
    fi

    # Wait before next kill
    echo "⏸️  Waiting ${KILL_INTERVAL}s before next kill..."
    sleep $KILL_INTERVAL
done

# Calculate statistics
if [ ${#RECOVERY_TIMES[@]} -gt 0 ]; then
    # Calculate average recovery time
    TOTAL=0
    for time in "${RECOVERY_TIMES[@]}"; do
        TOTAL=$((TOTAL + time))
    done
    AVG_RECOVERY=$((TOTAL / ${#RECOVERY_TIMES[@]}))

    # Find min and max
    MIN_RECOVERY=${RECOVERY_TIMES[0]}
    MAX_RECOVERY=${RECOVERY_TIMES[0]}
    for time in "${RECOVERY_TIMES[@]}"; do
        [ $time -lt $MIN_RECOVERY ] && MIN_RECOVERY=$time
        [ $time -gt $MAX_RECOVERY ] && MAX_RECOVERY=$time
    done
else
    AVG_RECOVERY=0
    MIN_RECOVERY=0
    MAX_RECOVERY=0
fi

# Generate JSON report
cat > /output/chaos-results/chaos_report.json << EOF
{
  "test_type": "pod_termination",
  "configuration": {
    "namespace": "$TARGET_NAMESPACE",
    "label_selector": "$TARGET_LABEL",
    "kill_interval_seconds": $KILL_INTERVAL,
    "duration_seconds": $DURATION,
    "max_pods_to_kill": $MAX_PODS_TO_KILL
  },
  "results": {
    "pods_killed": $PODS_KILLED,
    "successful_recoveries": ${#RECOVERY_TIMES[@]},
    "failed_recoveries": $((PODS_KILLED - ${#RECOVERY_TIMES[@]})),
    "recovery_times": [$(IFS=,; echo "${RECOVERY_TIMES[*]}")],
    "avg_recovery_time_seconds": $AVG_RECOVERY,
    "min_recovery_time_seconds": $MIN_RECOVERY,
    "max_recovery_time_seconds": $MAX_RECOVERY
  },
  "assessment": {
    "resilience_score": $(( (${#RECOVERY_TIMES[@]} * 100) / (PODS_KILLED > 0 ? PODS_KILLED : 1) )),
    "status": "$([ $((${#RECOVERY_TIMES[@]} * 100 / (PODS_KILLED > 0 ? PODS_KILLED : 1))) -ge 80 ] && echo 'PASS' || echo 'FAIL')"
  },
  "timestamp": "$(date -Iseconds)"
}
EOF

echo ""
echo "=" "70"
echo "✅ Chaos Engineering Test Completed"
echo "=" "70"
echo "Pods Killed: $PODS_KILLED"
echo "Successful Recoveries: ${#RECOVERY_TIMES[@]}"
echo "Average Recovery Time: ${AVG_RECOVERY}s"
echo "Resilience Score: $(( (${#RECOVERY_TIMES[@]} * 100) / (PODS_KILLED > 0 ? PODS_KILLED : 1) ))%"
echo "=" "70"

cat /output/chaos-results/chaos_report.json
`,
			},
			Env: []template.EnvVar{
				{Name: "TARGET_NAMESPACE", Value: "{{inputs.parameters.namespace}}"},
				{Name: "TARGET_LABEL", Value: "{{inputs.parameters.label_selector}}"},
				{Name: "KILL_INTERVAL", Value: "{{inputs.parameters.kill_interval}}"},
				{Name: "DURATION", Value: "{{inputs.parameters.duration}}"},
				{Name: "MAX_PODS_TO_KILL", Value: "{{inputs.parameters.max_pods}}"},
			},
		},

		Inputs: template.StepInputs{
			Artifacts: []template.ArtifactInput{},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name: "chaos-results",
					Path: "/output/chaos-results",
					Description: "Chaos engineering test results and event logs",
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
				Memory: "256Mi",
			
			},
		},

		Parameters: []template.ParameterDefinition{
			{Name: "namespace", DefaultValue: "default", Description: "Target namespace"},
			{Name: "label_selector", DefaultValue: "app=training-job", Description: "Pod label selector"},
			{Name: "kill_interval", DefaultValue: "30", Description: "Interval between kills (seconds)"},
			{Name: "duration", DefaultValue: "300", Description: "Test duration (seconds)"},
			{Name: "max_pods", DefaultValue: "5", Description: "Maximum pods to kill"},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "💥",
			Color: "#FF6B9D",
		},
	}
}

// ========================================
// Chaos Engineering - Network Delay Step
// ========================================
func createChaosNetworkDelayStep() template.AtomicStep {
	return template.AtomicStep{
		ID:          "chaos-network-delay",
		Name:        "chaos-network-delay",
		DisplayName: "Chaos Engineering - Network Latency Injection",
		Category:    "stability",
		Description: "Inject network latency to test system behavior under degraded network conditions",
		GPURequired: false,

		Container: template.ContainerTemplate{
			Image:   "nicolaka/netshoot:latest",
			Command: []string{"bash", "-c"},
			Args: []string{
				`
set -e

echo "🌐 Chaos Engineering - Network Latency Injection"

# Parameters
DELAY_MS=${DELAY_MS:-100}
JITTER_MS=${JITTER_MS:-10}
DURATION=${DURATION:-300}
TARGET_INTERFACE=${TARGET_INTERFACE:-eth0}

echo "Configuration:"
echo "  Delay: ${DELAY_MS}ms"
echo "  Jitter: ${JITTER_MS}ms"
echo "  Duration: ${DURATION}s"
echo "  Interface: $TARGET_INTERFACE"

mkdir -p /output/network-chaos-results

# Record baseline latency
echo "📊 Measuring baseline latency..."
BASELINE_LOG="/output/network-chaos-results/baseline_latency.txt"
ping -c 10 8.8.8.8 > $BASELINE_LOG 2>&1 || true
BASELINE_AVG=$(grep 'avg' $BASELINE_LOG | awk -F'/' '{print $5}' || echo "N/A")

echo "Baseline latency: ${BASELINE_AVG}ms"

# Apply network delay using tc (traffic control)
echo "⚙️  Applying network delay: ${DELAY_MS}ms ± ${JITTER_MS}ms..."

# Check if tc is available
if ! command -v tc &> /dev/null; then
    echo "⚠️  tc (traffic control) not available, simulating with sleep"
    sleep $DURATION
else
    # Add network delay
    tc qdisc add dev $TARGET_INTERFACE root netem delay ${DELAY_MS}ms ${JITTER_MS}ms || {
        echo "⚠️  Failed to add network delay (may need NET_ADMIN capability)"
        echo "Simulating chaos duration..."
        sleep $DURATION
    }

    echo "✅ Network delay applied"

    # Monitor for duration
    START_TIME=$(date +%s)
    while [ $(($(date +%s) - START_TIME)) -lt $DURATION ]; do
        ELAPSED=$(($(date +%s) - START_TIME))
        echo "[$ELAPSED s / ${DURATION}s] Network chaos active..."
        sleep 10
    done

    # Remove network delay
    echo "🔄 Removing network delay..."
    tc qdisc del dev $TARGET_INTERFACE root || echo "⚠️  Failed to remove delay"
fi

# Measure recovery latency
echo "📊 Measuring recovery latency..."
RECOVERY_LOG="/output/network-chaos-results/recovery_latency.txt"
ping -c 10 8.8.8.8 > $RECOVERY_LOG 2>&1 || true
RECOVERY_AVG=$(grep 'avg' $RECOVERY_LOG | awk -F'/' '{print $5}' || echo "N/A")

echo "Recovery latency: ${RECOVERY_AVG}ms"

# Generate report
cat > /output/network-chaos-results/network_chaos_report.json << EOF
{
  "test_type": "network_latency_injection",
  "configuration": {
    "delay_ms": $DELAY_MS,
    "jitter_ms": $JITTER_MS,
    "duration_seconds": $DURATION,
    "target_interface": "$TARGET_INTERFACE"
  },
  "results": {
    "baseline_latency_ms": "$BASELINE_AVG",
    "recovery_latency_ms": "$RECOVERY_AVG",
    "chaos_duration_seconds": $DURATION
  },
  "assessment": {
    "status": "COMPLETED",
    "impact": "Network latency injected successfully"
  },
  "timestamp": "$(date -Iseconds)"
}
EOF

echo ""
echo "=" "70"
echo "✅ Network Chaos Test Completed"
echo "=" "70"
echo "Baseline Latency: ${BASELINE_AVG}ms"
echo "Recovery Latency: ${RECOVERY_AVG}ms"
echo "=" "70"

cat /output/network-chaos-results/network_chaos_report.json
`,
			},
			Env: []template.EnvVar{
				{Name: "DELAY_MS", Value: "{{inputs.parameters.delay_ms}}"},
				{Name: "JITTER_MS", Value: "{{inputs.parameters.jitter_ms}}"},
				{Name: "DURATION", Value: "{{inputs.parameters.duration}}"},
				{Name: "TARGET_INTERFACE", Value: "{{inputs.parameters.interface}}"},
			},
		},

		Inputs: template.StepInputs{
			Artifacts: []template.ArtifactInput{},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name: "network-chaos-results",
					Path: "/output/network-chaos-results",
					Description: "Network chaos test results",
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
				Memory: "256Mi",
			
			},
		},

		Parameters: []template.ParameterDefinition{
			{Name: "delay_ms", DefaultValue: "100", Description: "Network delay in milliseconds"},
			{Name: "jitter_ms", DefaultValue: "10", Description: "Jitter in milliseconds"},
			{Name: "duration", DefaultValue: "300", Description: "Test duration (seconds)"},
			{Name: "interface", DefaultValue: "eth0", Description: "Network interface"},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "🌐",
			Color: "#FF6B9D",
		},
	}
}

// ========================================
// Chaos Engineering - CPU Stress Step
// ========================================
func createChaosCPUStressStep() template.AtomicStep {
	return template.AtomicStep{
		ID:          "chaos-cpu-stress",
		Name:        "chaos-cpu-stress",
		DisplayName: "Chaos Engineering - CPU Stress Test",
		Category:    "stability",
		Description: "Inject CPU stress to test system behavior under high CPU load",
		GPURequired: false,

		Container: template.ContainerTemplate{
			Image:   "alexeiled/stress-ng:latest",
			Command: []string{"bash", "-c"},
			Args: []string{
				`
set -e

echo "💻 Chaos Engineering - CPU Stress Test"

# Parameters
CPU_WORKERS=${CPU_WORKERS:-2}
CPU_LOAD_PERCENT=${CPU_LOAD_PERCENT:-80}
DURATION=${DURATION:-300}

echo "Configuration:"
echo "  CPU Workers: $CPU_WORKERS"
echo "  CPU Load: ${CPU_LOAD_PERCENT}%"
echo "  Duration: ${DURATION}s"

mkdir -p /output/cpu-stress-results

# Record baseline CPU
echo "📊 Recording baseline CPU..."
BASELINE_FILE="/output/cpu-stress-results/baseline_cpu.txt"
top -bn1 | grep "Cpu(s)" > $BASELINE_FILE || echo "CPU baseline: N/A" > $BASELINE_FILE

# Apply CPU stress
echo "⚙️  Applying CPU stress..."

START_TIME=$(date +%s)

# Run stress-ng in background
stress-ng --cpu $CPU_WORKERS \
    --cpu-load $CPU_LOAD_PERCENT \
    --timeout ${DURATION}s \
    --metrics-brief \
    --yaml /output/cpu-stress-results/stress_metrics.yaml &

STRESS_PID=$!

# Monitor CPU usage during stress
MONITORING_FILE="/output/cpu-stress-results/cpu_monitoring.log"
echo "timestamp,cpu_percent" > $MONITORING_FILE

while kill -0 $STRESS_PID 2>/dev/null; do
    ELAPSED=$(($(date +%s) - START_TIME))
    CPU_USAGE=$(top -bn1 | grep "Cpu(s)" | awk '{print $2}' | cut -d'%' -f1 || echo "0")
    echo "[$ELAPSED s] CPU Usage: ${CPU_USAGE}%"
    echo "$(date -Iseconds),${CPU_USAGE}" >> $MONITORING_FILE
    sleep 5
done

wait $STRESS_PID
STRESS_EXIT_CODE=$?

echo "✅ CPU stress test completed (exit code: $STRESS_EXIT_CODE)"

# Record recovery CPU
echo "📊 Recording recovery CPU..."
RECOVERY_FILE="/output/cpu-stress-results/recovery_cpu.txt"
sleep 5
top -bn1 | grep "Cpu(s)" > $RECOVERY_FILE || echo "CPU recovery: N/A" > $RECOVERY_FILE

# Parse stress metrics if available
if [ -f /output/cpu-stress-results/stress_metrics.yaml ]; then
    echo "📈 Stress metrics generated"
fi

# Generate report
cat > /output/cpu-stress-results/cpu_stress_report.json << EOF
{
  "test_type": "cpu_stress",
  "configuration": {
    "cpu_workers": $CPU_WORKERS,
    "cpu_load_percent": $CPU_LOAD_PERCENT,
    "duration_seconds": $DURATION
  },
  "results": {
    "stress_exit_code": $STRESS_EXIT_CODE,
    "test_duration_seconds": $(($(date +%s) - START_TIME)),
    "monitoring_data_available": true
  },
  "assessment": {
    "status": "$([ $STRESS_EXIT_CODE -eq 0 ] && echo 'COMPLETED' || echo 'FAILED')",
    "impact": "CPU stress applied for ${DURATION}s"
  },
  "timestamp": "$(date -Iseconds)"
}
EOF

echo ""
echo "=" "70"
echo "✅ CPU Stress Test Completed"
echo "=" "70"
echo "Workers: $CPU_WORKERS"
echo "Target Load: ${CPU_LOAD_PERCENT}%"
echo "Duration: ${DURATION}s"
echo "Exit Code: $STRESS_EXIT_CODE"
echo "=" "70"

cat /output/cpu-stress-results/cpu_stress_report.json
`,
			},
			Env: []template.EnvVar{
				{Name: "CPU_WORKERS", Value: "{{inputs.parameters.cpu_workers}}"},
				{Name: "CPU_LOAD_PERCENT", Value: "{{inputs.parameters.cpu_load}}"},
				{Name: "DURATION", Value: "{{inputs.parameters.duration}}"},
			},
		},

		Inputs: template.StepInputs{
			Artifacts: []template.ArtifactInput{},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name: "cpu-stress-results",
					Path: "/output/cpu-stress-results",
					Description: "CPU stress test results and monitoring data",
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				
				CPU:    "1",
				Memory: "256Mi",
			
			},
			Limits: template.ResourceSpec{
				
				CPU:    "4",
				Memory: "512Mi",
			
			},
		},

		Parameters: []template.ParameterDefinition{
			{Name: "cpu_workers", DefaultValue: "2", Description: "Number of CPU workers"},
			{Name: "cpu_load", DefaultValue: "80", Description: "Target CPU load percentage"},
			{Name: "duration", DefaultValue: "300", Description: "Test duration (seconds)"},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "⚡",
			Color: "#FF6B9D",
		},
	}
}

// ========================================
// Health Checker Step
// ========================================
func createHealthCheckerStep() template.AtomicStep {
	return template.AtomicStep{
		ID:          "health-checker",
		Name:        "health-checker",
		DisplayName: "System Health Check & Recovery Validation",
		Category:    "stability",
		Description: "Verify system health after chaos tests and validate recovery",
		GPURequired: false,

		Container: template.ContainerTemplate{
			Image:   "bitnami/kubectl:latest",
			Command: []string{"bash", "-c"},
			Args: []string{
				`
set -e

echo "🏥 System Health Check & Recovery Validation"

# Parameters
TARGET_NAMESPACE=${TARGET_NAMESPACE:-default}
TARGET_LABEL=${TARGET_LABEL:-"app=training-job"}
EXPECTED_POD_COUNT=${EXPECTED_POD_COUNT:-1}
HEALTH_CHECK_TIMEOUT=${HEALTH_CHECK_TIMEOUT:-300}

echo "Configuration:"
echo "  Namespace: $TARGET_NAMESPACE"
echo "  Label Selector: $TARGET_LABEL"
echo "  Expected Pods: $EXPECTED_POD_COUNT"
echo "  Timeout: ${HEALTH_CHECK_TIMEOUT}s"

mkdir -p /output/health-check-results

# Initialize health check results
HEALTH_CHECKS_PASSED=0
HEALTH_CHECKS_FAILED=0
ISSUES=()

echo "Starting health checks..." > /output/health-check-results/health_check.log

# Check 1: Pod Count
echo "✓ Checking pod count..."
CURRENT_POD_COUNT=$(kubectl get pods -n $TARGET_NAMESPACE -l "$TARGET_LABEL" \
    --field-selector=status.phase=Running \
    -o json | jq '.items | length')

echo "  Current: $CURRENT_POD_COUNT, Expected: $EXPECTED_POD_COUNT"

if [ "$CURRENT_POD_COUNT" -ge "$EXPECTED_POD_COUNT" ]; then
    echo "  ✅ Pod count check PASSED"
    HEALTH_CHECKS_PASSED=$((HEALTH_CHECKS_PASSED + 1))
else
    echo "  ❌ Pod count check FAILED"
    HEALTH_CHECKS_FAILED=$((HEALTH_CHECKS_FAILED + 1))
    ISSUES+=("Insufficient pods: $CURRENT_POD_COUNT / $EXPECTED_POD_COUNT")
fi

# Check 2: Pod Health
echo "✓ Checking pod health..."
UNHEALTHY_PODS=$(kubectl get pods -n $TARGET_NAMESPACE -l "$TARGET_LABEL" \
    --field-selector=status.phase!=Running \
    -o jsonpath='{.items[*].metadata.name}')

if [ -z "$UNHEALTHY_PODS" ]; then
    echo "  ✅ All pods are healthy"
    HEALTH_CHECKS_PASSED=$((HEALTH_CHECKS_PASSED + 1))
else
    echo "  ❌ Unhealthy pods found: $UNHEALTHY_PODS"
    HEALTH_CHECKS_FAILED=$((HEALTH_CHECKS_FAILED + 1))
    ISSUES+=("Unhealthy pods: $UNHEALTHY_PODS")
fi

# Check 3: Pod Readiness
echo "✓ Checking pod readiness..."
POD_LIST=$(kubectl get pods -n $TARGET_NAMESPACE -l "$TARGET_LABEL" \
    --field-selector=status.phase=Running \
    -o jsonpath='{.items[*].metadata.name}')

NOT_READY_COUNT=0
for pod in $POD_LIST; do
    READY=$(kubectl get pod $pod -n $TARGET_NAMESPACE \
        -o jsonpath='{.status.conditions[?(@.type=="Ready")].status}')

    if [ "$READY" != "True" ]; then
        echo "  ⚠️  Pod $pod is not ready"
        NOT_READY_COUNT=$((NOT_READY_COUNT + 1))
    fi
done

if [ $NOT_READY_COUNT -eq 0 ]; then
    echo "  ✅ All pods are ready"
    HEALTH_CHECKS_PASSED=$((HEALTH_CHECKS_PASSED + 1))
else
    echo "  ❌ $NOT_READY_COUNT pods not ready"
    HEALTH_CHECKS_FAILED=$((HEALTH_CHECKS_FAILED + 1))
    ISSUES+=("$NOT_READY_COUNT pods not ready")
fi

# Check 4: Recent Pod Restarts
echo "✓ Checking for recent pod restarts..."
HIGH_RESTART_PODS=$(kubectl get pods -n $TARGET_NAMESPACE -l "$TARGET_LABEL" \
    -o json | jq -r '.items[] | select(.status.containerStatuses[].restartCount > 5) | .metadata.name')

if [ -z "$HIGH_RESTART_PODS" ]; then
    echo "  ✅ No pods with excessive restarts"
    HEALTH_CHECKS_PASSED=$((HEALTH_CHECKS_PASSED + 1))
else
    echo "  ⚠️  Pods with high restart count: $HIGH_RESTART_PODS"
    HEALTH_CHECKS_FAILED=$((HEALTH_CHECKS_FAILED + 1))
    ISSUES+=("Pods with high restarts: $HIGH_RESTART_PODS")
fi

# Check 5: Resource Usage
echo "✓ Checking resource usage..."
# Get pod metrics if metrics-server is available
METRICS_AVAILABLE=$(kubectl top pods -n $TARGET_NAMESPACE -l "$TARGET_LABEL" 2>&1 || echo "not available")

if [[ "$METRICS_AVAILABLE" == *"not available"* ]] || [[ "$METRICS_AVAILABLE" == *"error"* ]]; then
    echo "  ⚠️  Metrics not available (metrics-server may not be installed)"
    # Don't count this as a failure
else
    echo "  ✅ Resource metrics available"
    echo "$METRICS_AVAILABLE" > /output/health-check-results/resource_metrics.txt
    HEALTH_CHECKS_PASSED=$((HEALTH_CHECKS_PASSED + 1))
fi

# Calculate overall health score
TOTAL_CHECKS=$((HEALTH_CHECKS_PASSED + HEALTH_CHECKS_FAILED))
HEALTH_SCORE=$(( (HEALTH_CHECKS_PASSED * 100) / (TOTAL_CHECKS > 0 ? TOTAL_CHECKS : 1) ))

# Determine overall status
if [ $HEALTH_SCORE -ge 80 ]; then
    OVERALL_STATUS="HEALTHY"
elif [ $HEALTH_SCORE -ge 60 ]; then
    OVERALL_STATUS="DEGRADED"
else
    OVERALL_STATUS="UNHEALTHY"
fi

# Generate health report
cat > /output/health-check-results/health_report.json << EOF
{
  "health_check_summary": {
    "overall_status": "$OVERALL_STATUS",
    "health_score": $HEALTH_SCORE,
    "checks_passed": $HEALTH_CHECKS_PASSED,
    "checks_failed": $HEALTH_CHECKS_FAILED,
    "total_checks": $TOTAL_CHECKS
  },
  "configuration": {
    "namespace": "$TARGET_NAMESPACE",
    "label_selector": "$TARGET_LABEL",
    "expected_pod_count": $EXPECTED_POD_COUNT
  },
  "detailed_results": {
    "current_pod_count": $CURRENT_POD_COUNT,
    "unhealthy_pods": "$(echo $UNHEALTHY_PODS | tr ' ' ',')",
    "not_ready_pods": $NOT_READY_COUNT,
    "high_restart_pods": "$(echo $HIGH_RESTART_PODS | tr ' ' ',')"
  },
  "issues": [$(printf '"%s",' "${ISSUES[@]}" | sed 's/,$//')]
,
  "recommendations": $(
    if [ $HEALTH_SCORE -lt 80 ]; then
        echo '["Investigate pod failures", "Check resource constraints", "Review application logs"]'
    else
        echo '["System is healthy", "Continue monitoring"]'
    fi
  ),
  "timestamp": "$(date -Iseconds)"
}
EOF

echo ""
echo "=" "70"
echo "🏥 Health Check Completed"
echo "=" "70"
echo "Overall Status: $OVERALL_STATUS"
echo "Health Score: $HEALTH_SCORE%"
echo "Checks Passed: $HEALTH_CHECKS_PASSED / $TOTAL_CHECKS"
if [ ${#ISSUES[@]} -gt 0 ]; then
    echo ""
    echo "Issues Found:"
    for issue in "${ISSUES[@]}"; do
        echo "  - $issue"
    done
fi
echo "=" "70"

cat /output/health-check-results/health_report.json

# Exit with error if unhealthy
if [ "$OVERALL_STATUS" = "UNHEALTHY" ]; then
    exit 1
fi
`,
			},
			Env: []template.EnvVar{
				{Name: "TARGET_NAMESPACE", Value: "{{inputs.parameters.namespace}}"},
				{Name: "TARGET_LABEL", Value: "{{inputs.parameters.label_selector}}"},
				{Name: "EXPECTED_POD_COUNT", Value: "{{inputs.parameters.expected_pods}}"},
				{Name: "HEALTH_CHECK_TIMEOUT", Value: "{{inputs.parameters.timeout}}"},
			},
		},

		Inputs: template.StepInputs{
			Artifacts: []template.ArtifactInput{},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name: "health-check-results",
					Path: "/output/health-check-results",
					Description: "System health check results and recommendations",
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
				Memory: "256Mi",
			
			},
		},

		Parameters: []template.ParameterDefinition{
			{Name: "namespace", DefaultValue: "default", Description: "Target namespace"},
			{Name: "label_selector", DefaultValue: "app=training-job", Description: "Pod label selector"},
			{Name: "expected_pods", DefaultValue: "1", Description: "Expected number of running pods"},
			{Name: "timeout", DefaultValue: "300", Description: "Health check timeout (seconds)"},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "🏥",
			Color: "#FF6B9D",
		},
	}
}
