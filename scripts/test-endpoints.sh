#!/usr/bin/env bash
# test-endpoints.sh - Comprehensive HTTP endpoint test script for Go AI-Ready Boilerplate
#
# Usage:
#   ./scripts/test-endpoints.sh [BASE_URL] [OPTIONS]
#
# Options:
#   -v, --verbose       Show detailed request payloads and responses
#   -s, --start-server  Automatically start the API server in background if not running
#   -h, --help          Show this help message
#
# Examples:
#   ./scripts/test-endpoints.sh
#   ./scripts/test-endpoints.sh http://localhost:8080
#   ./scripts/test-endpoints.sh http://localhost:8080 -v
#   ./scripts/test-endpoints.sh --start-server

set -u

# --- Colors & formatting ---
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[0;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
BOLD='\033[1m'
NC='\033[0m' # No Color

# --- Defaults ---
BASE_URL="http://localhost:8080"
VERBOSE=false
AUTO_START=false
SERVER_PID=""

# Parse arguments
while [[ $# -gt 0 ]]; do
    case "$1" in
        -h|--help)
            echo -e "${BOLD}Usage:${NC} $0 [BASE_URL] [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  -v, --verbose       Show detailed request & response output"
            echo "  -s, --start-server  Start the local server automatically if not running"
            echo "  -h, --help          Show this help message"
            echo ""
            echo "Examples:"
            echo "  $0"
            echo "  $0 http://localhost:8080"
            echo "  $0 http://localhost:8080 -v"
            echo "  $0 --start-server"
            exit 0
            ;;
        -v|--verbose)
            VERBOSE=true
            shift
            ;;
        -s|--start-server)
            AUTO_START=true
            shift
            ;;
        http://*|https://*)
            BASE_URL="$1"
            shift
            ;;
        *)
            if [[ "$1" =~ ^[0-9]+$ ]]; then
                BASE_URL="http://localhost:$1"
            else
                echo -e "${RED}Unknown argument: $1${NC}"
                exit 1
            fi
            shift
            ;;
    esac
done

# Strip trailing slash if present
BASE_URL="${BASE_URL%/}"

# --- Test counters ---
TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0

# --- Helper functions ---

log_info() {
    echo -e "${CYAN}ℹ${NC} $1"
}

log_pass() {
    echo -e "${GREEN}✓ PASS${NC} $1"
}

log_fail() {
    echo -e "${RED}✗ FAIL${NC} $1"
    if [ -n "${2:-}" ]; then
        echo -e "  ${RED}Error:${NC} $2"
    fi
}

cleanup() {
    if [ -n "$SERVER_PID" ]; then
        echo ""
        log_info "Stopping background server (PID: $SERVER_PID)..."
        kill "$SERVER_PID" 2>/dev/null || true
        wait "$SERVER_PID" 2>/dev/null || true
    fi
}
trap cleanup EXIT INT TERM

# Robust JSON extraction helper (works with or without jq)
extract_json_field() {
    local json="$1"
    local field="$2"
    if command -v jq >/dev/null 2>&1; then
        echo "$json" | jq -r "$field // empty" 2>/dev/null
    else
        # Fallback simple string extraction for key: "value"
        local key
        key=$(echo "$field" | sed 's/^\.//' | sed 's/\[.*\]//')
        echo "$json" | grep -o "\"$key\"[[:space:]]*:[[:space:]]*\"[^\"]*\"" | head -1 | sed "s/\"$key\"[[:space:]]*:[[:space:]]*\"//;s/\"$//"
    fi
}

extract_json_array_ids() {
    local json="$1"
    local path="$2"
    if command -v jq >/dev/null 2>&1; then
        echo "$json" | jq -r "${path}[].id // empty" 2>/dev/null
    else
        echo "$json" | grep -o '"id"[[:space:]]*:[[:space:]]*"[^"]*"' | sed 's/"id"[[:space:]]*:[[:space:]]*"//;s/"$//'
    fi
}

format_json() {
    local json="$1"
    if command -v jq >/dev/null 2>&1; then
        echo "$json" | jq . 2>/dev/null || echo "$json"
    else
        echo "$json"
    fi
}

# Perform HTTP request
# Returns: STDOUT will contain the response body, and HTTP_STATUS code is captured
http_request() {
    local method="$1"
    local endpoint="$2"
    local data="${3:-}"
    local url="${BASE_URL}${endpoint}"

    local curl_cmd=(curl -s -w "\n%{http_code}" -X "$method" "$url" -H "Content-Type: application/json")

    if [ -n "$data" ]; then
        curl_cmd+=(-d "$data")
    fi

    local raw_output
    raw_output=$("${curl_cmd[@]}" 2>/dev/null) || raw_output=$'\n000'

    # The last line is the HTTP status code
    HTTP_STATUS=$(echo "$raw_output" | tail -n1)
    HTTP_BODY=$(echo "$raw_output" | sed '$d')
}

# Test assertion wrapper
run_test() {
    local test_name="$1"
    local method="$2"
    local endpoint="$3"
    local expected_status="$4"
    local data="${5:-}"
    local validator_func="${6:-}"

    TOTAL_TESTS=$((TOTAL_TESTS + 1))

    if [ "$VERBOSE" = true ]; then
        echo ""
        echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
        echo -e "${BOLD}TEST #$TOTAL_TESTS:${NC} $test_name"
        echo -e "${CYAN}Request:${NC} $method ${BASE_URL}${endpoint}"
        if [ -n "$data" ]; then
            echo -e "${CYAN}Payload:${NC} $(format_json "$data")"
        fi
    fi

    http_request "$method" "$endpoint" "$data"

    if [ "$VERBOSE" = true ]; then
        echo -e "${CYAN}Status:${NC}  $HTTP_STATUS (expected: $expected_status)"
        echo -e "${CYAN}Response:${NC} $(format_json "$HTTP_BODY")"
    fi

    local failed=false
    local fail_reason=""

    # Check status code
    if [ "$HTTP_STATUS" != "$expected_status" ]; then
        failed=true
        fail_reason="Expected HTTP status $expected_status, got $HTTP_STATUS"
    elif [ -n "$validator_func" ]; then
        # Run custom validator function
        if ! $validator_func "$HTTP_BODY"; then
            failed=true
            fail_reason="${VALIDATION_ERROR:-Custom response validation failed}"
        fi
    fi

    if [ "$failed" = true ]; then
        FAILED_TESTS=$((FAILED_TESTS + 1))
        log_fail "$test_name ($method $endpoint)" "$fail_reason"
        if [ "$VERBOSE" = false ]; then
            echo -e "  ${YELLOW}Response was (${HTTP_STATUS}):${NC} $HTTP_BODY"
        fi
        return 1
    else
        PASSED_TESTS=$((PASSED_TESTS + 1))
        log_pass "$test_name ($method $endpoint -> $HTTP_STATUS)"
        return 0
    fi
}

# --- Check or start server ---
echo -e "${BOLD}====================================================${NC}"
echo -e "${BOLD}     Go AI-Ready Boilerplate - Endpoints Tester     ${NC}"
echo -e "${BOLD}====================================================${NC}"
log_info "Target Base URL: ${BOLD}${BASE_URL}${NC}"

# Check server connectivity
http_request "GET" "/healthz"
if [ "$HTTP_STATUS" = "000" ] || [ "$HTTP_STATUS" = "" ]; then
    if [ "$AUTO_START" = true ]; then
        log_info "Server not reachable at ${BASE_URL}. Starting local server..."
        go run . api >/dev/null 2>&1 &
        SERVER_PID=$!
        log_info "Started background server with PID $SERVER_PID. Waiting for readiness..."

        # Wait up to 10 seconds for server to start
        READY=false
        for i in {1..20}; do
            sleep 0.5
            http_request "GET" "/healthz"
            if [ "$HTTP_STATUS" = "200" ]; then
                READY=true
                break
            fi
        done

        if [ "$READY" = false ]; then
            echo -e "${RED}Error: Server failed to start within timeout.${NC}"
            exit 1
        fi
        log_info "Server is up and ready!"
    else
        echo -e "${RED}Error: Cannot connect to server at ${BASE_URL}${NC}"
        echo -e "${YELLOW}Please start the server first with:${NC} make run"
        echo -e "${YELLOW}Or run this script with --start-server to start it automatically:${NC}"
        echo "  $0 --start-server"
        exit 1
    fi
fi

echo ""
echo -e "${BOLD}Running Endpoints Test Suite...${NC}"
echo "----------------------------------------------------"

# --- 1. Health & Probe Endpoints ---
echo -e "\n${BOLD}[1/5] Health & System Endpoints${NC}"

validate_healthz() {
    local status
    status=$(extract_json_field "$1" ".status")
    if [ "$status" != "ok" ]; then
        VALIDATION_ERROR="Expected status 'ok', got '$status'"
        return 1
    fi
    return 0
}

validate_readyz() {
    local status
    status=$(extract_json_field "$1" ".status")
    if [ "$status" != "ready" ]; then
        VALIDATION_ERROR="Expected status 'ready', got '$status'"
        return 1
    fi
    return 0
}

run_test "Liveness Probe" "GET" "/healthz" "200" "" validate_healthz
run_test "Readiness Probe" "GET" "/readyz" "200" "" validate_readyz
run_test "Swagger Documentation" "GET" "/swagger/doc.json" "200"

# --- 2. Single Task Lifecycle ---
echo -e "\n${BOLD}[2/5] Task CRUD & State Machine${NC}"

CREATED_TASK_ID=""

validate_create_task() {
    CREATED_TASK_ID=$(extract_json_field "$1" ".id")
    local status
    status=$(extract_json_field "$1" ".status")
    local title
    title=$(extract_json_field "$1" ".title")

    if [ -z "$CREATED_TASK_ID" ]; then
        VALIDATION_ERROR="No ID returned in created task response"
        return 1
    fi
    if [ "$status" != "TODO" ]; then
        VALIDATION_ERROR="Expected initial status TODO, got '$status'"
        return 1
    fi
    if [ "$title" != "Automated Test Task" ]; then
        VALIDATION_ERROR="Expected title 'Automated Test Task', got '$title'"
        return 1
    fi
    return 0
}

# Create Task
TASK_PAYLOAD='{"title":"Automated Test Task","description":"Testing endpoint script","due_at":"2026-12-31T23:59:59Z"}'
run_test "Create Task" "POST" "/v1/tasks" "201" "$TASK_PAYLOAD" validate_create_task

if [ -n "$CREATED_TASK_ID" ]; then
    # Get Task
    validate_get_task() {
        local id
        id=$(extract_json_field "$1" ".id")
        if [ "$id" != "$CREATED_TASK_ID" ]; then
            VALIDATION_ERROR="Expected task ID '$CREATED_TASK_ID', got '$id'"
            return 1
        fi
        return 0
    }
    run_test "Get Task by ID" "GET" "/v1/tasks/$CREATED_TASK_ID" "200" "" validate_get_task

    # List Tasks
    run_test "List All Tasks" "GET" "/v1/tasks" "200"

    # Filter Tasks by status TODO
    run_test "Filter Tasks (status=TODO)" "GET" "/v1/tasks?status=TODO" "200"

    # Update Task
    UPDATE_PAYLOAD='{"title":"Updated Task Title","description":"Updated task description"}'
    validate_update_task() {
        local title
        title=$(extract_json_field "$1" ".title")
        if [ "$title" != "Updated Task Title" ]; then
            VALIDATION_ERROR="Expected updated title 'Updated Task Title', got '$title'"
            return 1
        fi
        return 0
    }
    run_test "Update Task" "PATCH" "/v1/tasks/$CREATED_TASK_ID" "200" "$UPDATE_PAYLOAD" validate_update_task

    # Transition Status: TODO -> IN_PROGRESS
    STATUS_IN_PROGRESS='{"status":"IN_PROGRESS"}'
    validate_status_in_progress() {
        local status
        status=$(extract_json_field "$1" ".status")
        if [ "$status" != "IN_PROGRESS" ]; then
            VALIDATION_ERROR="Expected status 'IN_PROGRESS', got '$status'"
            return 1
        fi
        return 0
    }
    run_test "Change Status (TODO -> IN_PROGRESS)" "POST" "/v1/tasks/$CREATED_TASK_ID/status" "200" "$STATUS_IN_PROGRESS" validate_status_in_progress

    # Transition Status: IN_PROGRESS -> DONE
    STATUS_DONE='{"status":"DONE"}'
    validate_status_done() {
        local status
        status=$(extract_json_field "$1" ".status")
        if [ "$status" != "DONE" ]; then
            VALIDATION_ERROR="Expected status 'DONE', got '$status'"
            return 1
        fi
        return 0
    }
    run_test "Change Status (IN_PROGRESS -> DONE)" "POST" "/v1/tasks/$CREATED_TASK_ID/status" "200" "$STATUS_DONE" validate_status_done

    # Illegal Transition: DONE -> TODO (should fail with 409 Conflict)
    STATUS_ILLEGAL='{"status":"TODO"}'
    run_test "Illegal Transition (DONE -> TODO fails)" "POST" "/v1/tasks/$CREATED_TASK_ID/status" "409" "$STATUS_ILLEGAL"
fi

# --- 3. Batch Tasks ---
echo -e "\n${BOLD}[3/5] Batch Task Operations${NC}"

BATCH_IDS=()
validate_batch_create() {
    local count=0
    if command -v jq >/dev/null 2>&1; then
        count=$(echo "$1" | jq '.tasks | length' 2>/dev/null || echo 0)
    else
        count=$(echo "$1" | grep -o '"id"' | wc -l | tr -d ' ')
    fi

    if [ "$count" -lt 2 ]; then
        VALIDATION_ERROR="Expected at least 2 tasks in batch response, got $count"
        return 1
    fi

    # Store batch IDs for deletion cleanup
    while IFS= read -r id; do
        if [ -n "$id" ]; then
            BATCH_IDS+=("$id")
        fi
    done < <(extract_json_array_ids "$1" ".tasks")

    return 0
}

BATCH_PAYLOAD='{"tasks":[{"title":"Batch Item 1","description":"Item 1 Desc"},{"title":"Batch Item 2","description":"Item 2 Desc"}]}'
run_test "Create Tasks in Batch" "POST" "/v1/tasks/batch" "201" "$BATCH_PAYLOAD" validate_batch_create

# --- 4. Audit Logs ---
echo -e "\n${BOLD}[4/5] Audit Log Endpoints${NC}"

validate_audit_logs() {
    # Verify response structure contains audit_logs
    if ! echo "$1" | grep -q "audit_logs"; then
        VALIDATION_ERROR="Expected 'audit_logs' array in response"
        return 1
    fi
    return 0
}

run_test "List All Audit Logs" "GET" "/v1/audit-logs" "200" "" validate_audit_logs
run_test "Filter Audit Logs by Entity Name" "GET" "/v1/audit-logs?entity_name=task" "200" "" validate_audit_logs

if [ -n "$CREATED_TASK_ID" ]; then
    run_test "Filter Audit Logs by Task Entity ID" "GET" "/v1/audit-logs?entity_name=task&entity_id=$CREATED_TASK_ID" "200" "" validate_audit_logs
fi

# --- 5. Error Handling & Cleanup ---
echo -e "\n${BOLD}[5/5] Error Handling & Cleanup Endpoints${NC}"

# Validation error: empty title
INVALID_TASK_PAYLOAD='{"title":"","description":"Missing title"}'
run_test "Create Task Invalid (Empty Title -> 422)" "POST" "/v1/tasks" "422" "$INVALID_TASK_PAYLOAD"

# Validation error: bad JSON format
run_test "Invalid JSON Payload (Malformed -> 400)" "POST" "/v1/tasks" "400" "invalid json format {"

# Not Found error
run_test "Get Non-existent Task (404)" "GET" "/v1/tasks/non-existent-task-id-12345" "404"
run_test "Update Non-existent Task (404)" "PATCH" "/v1/tasks/non-existent-task-id-12345" "404" '{"title":"nope"}'

# Delete single task
if [ -n "$CREATED_TASK_ID" ]; then
    run_test "Delete Task" "DELETE" "/v1/tasks/$CREATED_TASK_ID" "204"
    run_test "Verify Deleted Task is 404" "GET" "/v1/tasks/$CREATED_TASK_ID" "404"
fi

# Cleanup batch tasks
for b_id in "${BATCH_IDS[@]}"; do
    if [ -n "$b_id" ]; then
        run_test "Cleanup Batch Task ($b_id)" "DELETE" "/v1/tasks/$b_id" "204"
    fi
done

# Idempotent delete for nonexistent task (returns 204 in boilerplate)
run_test "Delete Non-existent Task (No-op 204)" "DELETE" "/v1/tasks/non-existent-task-id-12345" "204"

# --- Summary ---
echo ""
echo -e "${BOLD}====================================================${NC}"
echo -e "${BOLD}                   Test Summary                     ${NC}"
echo -e "${BOLD}====================================================${NC}"
echo -e "Total Endpoints Tested: ${BOLD}$TOTAL_TESTS${NC}"
echo -e "Passed:                 ${GREEN}${BOLD}$PASSED_TESTS${NC}"

if [ "$FAILED_TESTS" -gt 0 ]; then
    echo -e "Failed:                 ${RED}${BOLD}$FAILED_TESTS${NC}"
    echo -e "\n${RED}${BOLD}Result: FAILED${NC}"
    exit 1
else
    echo -e "Failed:                 ${BOLD}0${NC}"
    echo -e "\n${GREEN}${BOLD}Result: ALL ENDPOINT TESTS PASSED! 🎉${NC}"
    exit 0
fi
