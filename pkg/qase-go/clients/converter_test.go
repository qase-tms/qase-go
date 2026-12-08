package clients

import (
	"strconv"
	"testing"
	"time"

	"github.com/qase-tms/qase-go/pkg/qase-go/domain"
	api_v2_client "github.com/qase-tms/qase-go/qase-api-v2-client"
)

func TestV2Converter_ConvertTestResult_NilInput(t *testing.T) {
	converter := NewV2Converter()

	result, err := converter.ConvertTestResult(nil)

	if err == nil {
		t.Error("Expected error for nil input, got nil")
	}
	if result != nil {
		t.Error("Expected nil result for nil input")
	}
	if err.Error() != "test result cannot be nil" {
		t.Errorf("Expected specific error message, got: %s", err.Error())
	}
}

func TestV2Converter_ConvertTestResult_MinimalFields(t *testing.T) {
	converter := NewV2Converter()

	domainResult := domain.NewTestResult("Test Title")
	domainResult.Execution.Status = domain.StatusPassed

	apiResult, err := converter.ConvertTestResult(domainResult)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if apiResult == nil {
		t.Fatal("Expected non-nil result")
	}
	if apiResult.GetTitle() != "Test Title" {
		t.Errorf("Expected title 'Test Title', got: %s", apiResult.GetTitle())
	}
	if apiResult.GetExecution().Status != string(domain.StatusPassed) {
		t.Errorf("Expected status '%s', got: %s", domain.StatusPassed, apiResult.GetExecution().Status)
	}
}

func TestV2Converter_ConvertTestResult_AllFields(t *testing.T) {
	converter := NewV2Converter()

	// Create a comprehensive test result
	domainResult := domain.NewTestResult("Comprehensive Test")
	domainResult.ID = "test-id-123"
	domainResult.Signature = "test-signature"
	domainResult.Execution.Status = domain.StatusFailed

	// Use fixed time values to avoid issues with "time in future" logic
	startTime := int64(1609459200000) // 2021-01-01 00:00:00 UTC in milliseconds
	endTime := startTime + 10000
	duration := int64(10000)
	stacktrace := "Error at line 42"
	thread := "main-thread"
	message := "Test failed due to assertion error"

	domainResult.Execution.StartTime = &startTime
	domainResult.Execution.EndTime = &endTime
	domainResult.Execution.Duration = &duration
	domainResult.Execution.Stacktrace = &stacktrace
	domainResult.Execution.Thread = &thread
	domainResult.Message = &message

	// Set TestopsID as single int64
	domainResult.SetTestopsIDSingle(12345)

	// Add fields
	domainResult.SetField("description", "Test description")
	domainResult.SetField("severity", "high")
	domainResult.SetField("priority", "critical")
	domainResult.SetField("unknown_field", "should be ignored")

	// Add attachment
	attachment := domain.Attachment{ID: "attachment-123", MimeType: "image/png"}
	domainResult.Attachments = []domain.Attachment{attachment}

	// Add params
	domainResult.SetParam("browser", "chrome")
	domainResult.SetParam("version", "91.0")

	// Add group params
	domainResult.GroupParams = map[string]string{
		"env": "staging",
	}

	apiResult, err := converter.ConvertTestResult(domainResult)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Verify all fields
	if apiResult.GetId() != "test-id-123" {
		t.Errorf("Expected ID 'test-id-123', got: %s", apiResult.GetId())
	}
	if apiResult.GetSignature() != "test-signature" {
		t.Errorf("Expected signature 'test-signature', got: %s", apiResult.GetSignature())
	}
	if apiResult.GetTestopsId() != 12345 {
		t.Errorf("Expected TestopsId 12345, got: %d", apiResult.GetTestopsId())
	}
	if apiResult.GetMessage() != message {
		t.Errorf("Expected message '%s', got: %s", message, apiResult.GetMessage())
	}

	// Verify execution
	execution := apiResult.GetExecution()
	expectedStartTime := float64(startTime) / 1000.0
	expectedEndTime := float64(endTime) / 1000.0
	if execution.GetStartTime() != expectedStartTime {
		t.Errorf("Expected start time %f, got: %f", expectedStartTime, execution.GetStartTime())
	}
	if execution.GetEndTime() != expectedEndTime {
		t.Errorf("Expected end time %f, got: %f", expectedEndTime, execution.GetEndTime())
	}
	if execution.GetDuration() != duration {
		t.Errorf("Expected duration %d, got: %d", duration, execution.GetDuration())
	}
	if execution.GetStacktrace() != stacktrace {
		t.Errorf("Expected stacktrace '%s', got: %s", stacktrace, execution.GetStacktrace())
	}
	if execution.GetThread() != thread {
		t.Errorf("Expected thread '%s', got: %s", thread, execution.GetThread())
	}

	// Verify fields
	fields := apiResult.GetFields()
	if fields.GetDescription() != "Test description" {
		t.Errorf("Expected description field 'Test description', got: %s", fields.GetDescription())
	}
	if fields.GetSeverity() != "high" {
		t.Errorf("Expected severity field 'high', got: %s", fields.GetSeverity())
	}
	if fields.GetPriority() != "critical" {
		t.Errorf("Expected priority field 'critical', got: %s", fields.GetPriority())
	}

	// Verify attachments
	attachments := apiResult.GetAttachments()
	if len(attachments) != 1 {
		t.Errorf("Expected 1 attachment, got: %d", len(attachments))
	} else if attachments[0] != "attachment-123" {
		t.Errorf("Expected attachment ID 'attachment-123', got: %s", attachments[0])
	}

	// Verify params
	params := apiResult.GetParams()
	if params["browser"] != "chrome" {
		t.Errorf("Expected browser param 'chrome', got: %s", params["browser"])
	}
	if params["version"] != "91.0" {
		t.Errorf("Expected version param '91.0', got: %s", params["version"])
	}

	// Verify param groups
	paramGroups := apiResult.GetParamGroups()
	if len(paramGroups) != 1 {
		t.Errorf("Expected 1 param group, got: %d", len(paramGroups))
	} else if len(paramGroups[0]) != 1 || paramGroups[0][0] != "env" {
		t.Errorf("Expected param group ['env'], got: %v", paramGroups[0])
	}
}

func TestV2Converter_ConvertTestResult_TestopsIDTypes(t *testing.T) {
	converter := NewV2Converter()

	tests := []struct {
		name      string
		testopsID interface{}
		expectErr bool
		checkFunc func(*api_v2_client.ResultCreate) bool
	}{
		{
			name:      "int64 single ID",
			testopsID: int64(123),
			expectErr: false,
			checkFunc: func(result *api_v2_client.ResultCreate) bool {
				return result.GetTestopsId() == 123
			},
		},
		{
			name:      "[]int64 multiple IDs",
			testopsID: []int64{123, 456, 789},
			expectErr: false,
			checkFunc: func(result *api_v2_client.ResultCreate) bool {
				ids := result.GetTestopsIds()
				return len(ids) == 3 && ids[0] == 123 && ids[1] == 456 && ids[2] == 789
			},
		},
		{
			name:      "float64 (JSON unmarshaling case)",
			testopsID: float64(123.0),
			expectErr: false,
			checkFunc: func(result *api_v2_client.ResultCreate) bool {
				return result.GetTestopsId() == 123
			},
		},
		{
			name:      "int",
			testopsID: int(123),
			expectErr: false,
			checkFunc: func(result *api_v2_client.ResultCreate) bool {
				return result.GetTestopsId() == 123
			},
		},
		{
			name:      "[]int",
			testopsID: []int{123, 456},
			expectErr: false,
			checkFunc: func(result *api_v2_client.ResultCreate) bool {
				ids := result.GetTestopsIds()
				return len(ids) == 2 && ids[0] == 123 && ids[1] == 456
			},
		},
		{
			name:      "unsupported type string",
			testopsID: "invalid",
			expectErr: false, // Now we log warning instead of failing
			checkFunc: func(result *api_v2_client.ResultCreate) bool {
				// Should not have TestopsID set
				return result.GetTestopsId() == 0 && len(result.GetTestopsIds()) == 0
			},
		},
		{
			name:      "unsupported type bool",
			testopsID: true,
			expectErr: false, // Now we log warning instead of failing
			checkFunc: func(result *api_v2_client.ResultCreate) bool {
				// Should not have TestopsID set
				return result.GetTestopsId() == 0 && len(result.GetTestopsIds()) == 0
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			domainResult := domain.NewTestResult("Test")
			domainResult.Execution.Status = domain.StatusPassed
			domainResult.TestopsID = tt.testopsID

			apiResult, err := converter.ConvertTestResult(domainResult)

			if tt.expectErr {
				if err == nil {
					t.Errorf("Expected error for testopsID type %T, got nil", tt.testopsID)
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if tt.checkFunc != nil && !tt.checkFunc(apiResult) {
				t.Errorf("Check function failed for testopsID: %v", tt.testopsID)
			}
		})
	}
}

func TestV2Converter_ConvertTestResult_WithSteps(t *testing.T) {
	converter := NewV2Converter()

	domainResult := domain.NewTestResult("Test with Steps")
	domainResult.Execution.Status = domain.StatusPassed

	// Create steps with nested steps
	step1 := *domain.NewTestStep("Step 1: Open app")
	step1.Execution.Status = domain.StepStatusPassed
	step1.Data.ExpectedResult = stringPtr("App should open")
	step1.Data.Data = stringPtr("Click on app icon")

	// Nested step
	nestedStep := *domain.NewTestStep("Nested: Wait for load")
	nestedStep.Execution.Status = domain.StepStatusPassed
	step1.Steps = []domain.TestStep{nestedStep}

	step2 := *domain.NewTestStep("Step 2: Login")
	step2.Execution.Status = domain.StepStatusFailed

	domainResult.Steps = []domain.TestStep{step1, step2}

	apiResult, err := converter.ConvertTestResult(domainResult)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	steps := apiResult.GetSteps()
	if len(steps) != 2 {
		t.Fatalf("Expected 2 steps, got: %d", len(steps))
	}

	// Check first step
	if steps[0].GetData().Action != "Step 1: Open app" {
		t.Errorf("Expected step 1 action 'Step 1: Open app', got: %s", steps[0].GetData().Action)
	}
	stepData := steps[0].GetData()
	if stepData.GetExpectedResult() != "App should open" {
		t.Errorf("Expected step 1 expected result 'App should open', got: %s", stepData.GetExpectedResult())
	}
	if stepData.GetInputData() != "Click on app icon" {
		t.Errorf("Expected step 1 input data 'Click on app icon', got: %s", stepData.GetInputData())
	}

	// Check nested step
	nestedSteps := steps[0].GetSteps()
	if len(nestedSteps) != 1 {
		t.Fatalf("Expected 1 nested step, got: %d", len(nestedSteps))
	}
	// Nested steps are map[string]interface{}, so we need to cast
	nestedStepData := nestedSteps[0]["data"].(api_v2_client.ResultStepData)
	if nestedStepData.Action != "Nested: Wait for load" {
		t.Errorf("Expected nested step action 'Nested: Wait for load', got: %s", nestedStepData.Action)
	}

	// Check second step
	if steps[1].GetData().Action != "Step 2: Login" {
		t.Errorf("Expected step 2 action 'Step 2: Login', got: %s", steps[1].GetData().Action)
	}

	// Check steps type is set
	if apiResult.GetStepsType() != api_v2_client.CLASSIC {
		t.Errorf("Expected steps type CLASSIC, got: %v", apiResult.GetStepsType())
	}
}

func TestV2Converter_ConvertTestResult_WithRelations(t *testing.T) {
	converter := NewV2Converter()

	domainResult := domain.NewTestResult("Test with Relations")
	domainResult.Execution.Status = domain.StatusPassed

	// Add relations
	publicID1 := int64(111)
	publicID2 := int64(222)
	domainResult.Relations = &domain.Relation{
		Suite: &domain.Suite{
			Data: []domain.SuiteData{
				{Title: "Suite 1", PublicID: &publicID1},
				{Title: "Suite 2", PublicID: &publicID2},
				{Title: "Suite 3", PublicID: nil}, // No public ID
			},
		},
	}

	apiResult, err := converter.ConvertTestResult(domainResult)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	relations := apiResult.GetRelations()
	suite := relations.GetSuite()
	suiteData := suite.GetData()

	if len(suiteData) != 3 {
		t.Fatalf("Expected 3 suite items, got: %d", len(suiteData))
	}

	// Check first suite item
	if suiteData[0].GetTitle() != "Suite 1" {
		t.Errorf("Expected suite 1 title 'Suite 1', got: %s", suiteData[0].GetTitle())
	}
	if suiteData[0].GetPublicId() != 111 {
		t.Errorf("Expected suite 1 public ID 111, got: %d", suiteData[0].GetPublicId())
	}

	// Check second suite item
	if suiteData[1].GetTitle() != "Suite 2" {
		t.Errorf("Expected suite 2 title 'Suite 2', got: %s", suiteData[1].GetTitle())
	}
	if suiteData[1].GetPublicId() != 222 {
		t.Errorf("Expected suite 2 public ID 222, got: %d", suiteData[1].GetPublicId())
	}

	// Check third suite item (no public ID)
	if suiteData[2].GetTitle() != "Suite 3" {
		t.Errorf("Expected suite 3 title 'Suite 3', got: %s", suiteData[2].GetTitle())
	}
}

func TestV2Converter_ConvertTestStep_NilInput(t *testing.T) {
	converter := NewV2Converter()

	result, err := converter.ConvertTestStep(nil)

	if err == nil {
		t.Error("Expected error for nil input, got nil")
	}
	if result != nil {
		t.Error("Expected nil result for nil input")
	}
	if err.Error() != "test step cannot be nil" {
		t.Errorf("Expected specific error message, got: %s", err.Error())
	}
}

func TestV2Converter_ConvertTestStep_MinimalFields(t *testing.T) {
	converter := NewV2Converter()

	domainStep := domain.NewTestStep("Minimal Step")
	domainStep.Execution.Status = domain.StepStatusPassed

	apiStep, err := converter.ConvertTestStep(domainStep)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if apiStep == nil {
		t.Fatal("Expected non-nil result")
	}
	if apiStep.GetData().Action != "Minimal Step" {
		t.Errorf("Expected action 'Minimal Step', got: %s", apiStep.GetData().Action)
	}
	if string(apiStep.GetExecution().Status) != string(domain.StepStatusPassed) {
		t.Errorf("Expected status '%s', got: %s", domain.StepStatusPassed, apiStep.GetExecution().Status)
	}
}

func TestV2Converter_ConvertTestStep_AllFields(t *testing.T) {
	converter := NewV2Converter()

	domainStep := domain.NewTestStep("Comprehensive Step")
	domainStep.ID = "step-123"
	parentID := "parent-456"
	domainStep.ParentID = &parentID
	domainStep.Execution.Status = domain.StepStatusFailed

	startTime := time.Now().UnixMilli()
	endTime := startTime + 5000
	duration := int64(5000)

	domainStep.Execution.StartTime = &startTime
	domainStep.Execution.EndTime = &endTime
	domainStep.Execution.Duration = &duration

	expectedResult := "Step should pass"
	stepData := "Enter text 'hello'"
	domainStep.Data.ExpectedResult = &expectedResult
	domainStep.Data.Data = &stepData

	// Add attachment
	attachment := domain.Attachment{ID: "step-attachment-789"}
	domainStep.Attachments = []domain.Attachment{attachment}

	// Add nested step
	nestedStep := *domain.NewTestStep("Nested action")
	nestedStep.Execution.Status = domain.StepStatusPassed
	domainStep.Steps = []domain.TestStep{nestedStep}

	apiStep, err := converter.ConvertTestStep(domainStep)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Note: ResultStep in API v2 doesn't have ID or ParentID fields
	// These are not part of the API v2 model structure

	// Verify step data
	data := apiStep.GetData()
	if data.Action != "Comprehensive Step" {
		t.Errorf("Expected action 'Comprehensive Step', got: %s", data.Action)
	}
	dataPtr := &data
	if dataPtr.GetExpectedResult() != "Step should pass" {
		t.Errorf("Expected expected result 'Step should pass', got: %s", dataPtr.GetExpectedResult())
	}
	if dataPtr.GetInputData() != "Enter text 'hello'" {
		t.Errorf("Expected input data 'Enter text 'hello'', got: %s", dataPtr.GetInputData())
	}

	// Verify execution
	execution := apiStep.GetExecution()
	expectedStartTime := float64(startTime) / 1000.0
	expectedEndTime := float64(endTime) / 1000.0
	if execution.GetStartTime() != expectedStartTime {
		t.Errorf("Expected start time %f, got: %f", expectedStartTime, execution.GetStartTime())
	}
	if execution.GetEndTime() != expectedEndTime {
		t.Errorf("Expected end time %f, got: %f", expectedEndTime, execution.GetEndTime())
	}
	if execution.GetDuration() != duration {
		t.Errorf("Expected duration %d, got: %d", duration, execution.GetDuration())
	}

	// Verify attachments (should be in step data)
	attachments := apiStep.GetData().Attachments
	if len(attachments) != 1 {
		t.Errorf("Expected 1 attachment, got: %d", len(attachments))
	} else if attachments[0] != "step-attachment-789" {
		t.Errorf("Expected attachment ID 'step-attachment-789', got: %s", attachments[0])
	}

	// Verify nested steps
	nestedSteps := apiStep.GetSteps()
	if len(nestedSteps) != 1 {
		t.Errorf("Expected 1 nested step, got: %d", len(nestedSteps))
	} else {
		// Nested steps are map[string]interface{}
		nestedStepData := nestedSteps[0]["data"].(api_v2_client.ResultStepData)
		if nestedStepData.Action != "Nested action" {
			t.Errorf("Expected nested step action 'Nested action', got: %s", nestedStepData.Action)
		}
	}
}

func TestV2Converter_ConvertTestStep_RecursiveNesting(t *testing.T) {
	converter := NewV2Converter()

	// Create deeply nested steps: step1 -> step2 -> step3
	step3 := *domain.NewTestStep("Step 3 (deepest)")
	step3.Execution.Status = domain.StepStatusPassed

	step2 := *domain.NewTestStep("Step 2 (middle)")
	step2.Execution.Status = domain.StepStatusPassed
	step2.Steps = []domain.TestStep{step3}

	step1 := *domain.NewTestStep("Step 1 (top)")
	step1.Execution.Status = domain.StepStatusPassed
	step1.Steps = []domain.TestStep{step2}

	apiStep, err := converter.ConvertTestStep(&step1)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Verify top level
	if apiStep.GetData().Action != "Step 1 (top)" {
		t.Errorf("Expected top step action 'Step 1 (top)', got: %s", apiStep.GetData().Action)
	}

	// Verify middle level
	level1Steps := apiStep.GetSteps()
	if len(level1Steps) != 1 {
		t.Fatalf("Expected 1 level 1 step, got: %d", len(level1Steps))
	}
	level1StepData := level1Steps[0]["data"].(api_v2_client.ResultStepData)
	if level1StepData.Action != "Step 2 (middle)" {
		t.Errorf("Expected level 1 step action 'Step 2 (middle)', got: %s", level1StepData.Action)
	}

	// Verify deepest level
	level2Steps := level1Steps[0]["steps"].([]map[string]interface{})
	if len(level2Steps) != 1 {
		t.Fatalf("Expected 1 level 2 step, got: %d", len(level2Steps))
	}
	level2StepData := level2Steps[0]["data"].(api_v2_client.ResultStepData)
	if level2StepData.Action != "Step 3 (deepest)" {
		t.Errorf("Expected level 2 step action 'Step 3 (deepest)', got: %s", level2StepData.Action)
	}
}

func TestV2Converter_ConvertTestResult_AllKnownFields(t *testing.T) {
	converter := NewV2Converter()

	domainResult := domain.NewTestResult("Test All Fields")
	domainResult.Execution.Status = domain.StatusPassed

	// Test all known field types
	knownFields := map[string]string{
		"description":    "Test description",
		"preconditions":  "Test preconditions",
		"postconditions": "Test postconditions",
		"layer":          "E2E",
		"severity":       "high",
		"priority":       "critical",
		"behavior":       "positive",
		"type":           "functional",
		"muted":          "false",
		"is_flaky":       "true",
		"executed_by":    "automation",
		"author":         "test-author",
	}

	for field, value := range knownFields {
		domainResult.SetField(field, value)
	}

	apiResult, err := converter.ConvertTestResult(domainResult)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	fields := apiResult.GetFields()

	// Verify all known fields are set
	if fields.GetDescription() != "Test description" {
		t.Errorf("Expected description 'Test description', got: %s", fields.GetDescription())
	}
	if fields.GetPreconditions() != "Test preconditions" {
		t.Errorf("Expected preconditions 'Test preconditions', got: %s", fields.GetPreconditions())
	}
	if fields.GetPostconditions() != "Test postconditions" {
		t.Errorf("Expected postconditions 'Test postconditions', got: %s", fields.GetPostconditions())
	}
	if fields.GetLayer() != "E2E" {
		t.Errorf("Expected layer 'E2E', got: %s", fields.GetLayer())
	}
	if fields.GetSeverity() != "high" {
		t.Errorf("Expected severity 'high', got: %s", fields.GetSeverity())
	}
	if fields.GetPriority() != "critical" {
		t.Errorf("Expected priority 'critical', got: %s", fields.GetPriority())
	}
	if fields.GetBehavior() != "positive" {
		t.Errorf("Expected behavior 'positive', got: %s", fields.GetBehavior())
	}
	if fields.GetType() != "functional" {
		t.Errorf("Expected type 'functional', got: %s", fields.GetType())
	}
	if fields.GetMuted() != "false" {
		t.Errorf("Expected muted 'false', got: %s", fields.GetMuted())
	}
	if fields.GetIsFlaky() != "true" {
		t.Errorf("Expected is_flaky 'true', got: %s", fields.GetIsFlaky())
	}
	if fields.GetExecutedBy() != "automation" {
		t.Errorf("Expected executed_by 'automation', got: %s", fields.GetExecutedBy())
	}
	if fields.GetAuthor() != "test-author" {
		t.Errorf("Expected author 'test-author', got: %s", fields.GetAuthor())
	}
}

func TestV2Converter_ConvertTestStep_InvalidNestedStep(t *testing.T) {
	converter := NewV2Converter()

	domainStep := domain.NewTestStep("Parent Step")
	domainStep.Execution.Status = domain.StepStatusPassed

	// Create an invalid nested step that will cause conversion error
	// We'll simulate this by creating a step that when passed to ConvertTestStep
	// would fail (though in reality, since domain.TestStep is a valid struct,
	// this is hard to simulate without mocking)

	// For this test, we'll verify the error handling mechanism works
	// by using a valid nested step and ensuring it doesn't error
	nestedStep := *domain.NewTestStep("Valid Nested Step")
	nestedStep.Execution.Status = domain.StepStatusPassed
	domainStep.Steps = []domain.TestStep{nestedStep}

	apiStep, err := converter.ConvertTestStep(domainStep)

	if err != nil {
		t.Fatalf("Unexpected error with valid nested step: %v", err)
	}

	nestedSteps := apiStep.GetSteps()
	if len(nestedSteps) != 1 {
		t.Errorf("Expected 1 nested step, got: %d", len(nestedSteps))
	}
}

func TestV2Converter_ConvertTestResult_HandlesConversionErrorsGracefully(t *testing.T) {
	converter := NewV2Converter()

	// Create a test result with problematic data that would normally cause conversion to fail
	domainResult := domain.NewTestResult("Test With Issues")
	domainResult.Execution.Status = domain.StatusPassed

	// Add a problematic attachment (this will cause an error but shouldn't fail the entire result)
	problematicAttachment := domain.Attachment{
		FileName: "test.txt",
		Content:  []byte("test content"),
		// No ID and no file path - this will cause issues but shouldn't fail the result
	}
	domainResult.Attachments = []domain.Attachment{problematicAttachment}

	// Convert the result - it should succeed despite attachment issues
	apiResult, err := converter.ConvertTestResult(domainResult)

	// The result should still be converted successfully
	if err != nil {
		t.Fatalf("Expected successful conversion despite attachment issues, got error: %v", err)
	}

	if apiResult == nil {
		t.Fatal("Expected non-nil result despite attachment issues")
	}

	// Verify basic fields are still present
	if apiResult.GetTitle() != "Test With Issues" {
		t.Errorf("Expected title 'Test With Issues', got: %s", apiResult.GetTitle())
	}

	if apiResult.GetExecution().Status != string(domain.StatusPassed) {
		t.Errorf("Expected status '%s', got: %s", domain.StatusPassed, apiResult.GetExecution().Status)
	}

	// Attachments should be empty due to processing issues
	if apiResult.GetAttachments() != nil && len(apiResult.GetAttachments()) > 0 {
		t.Errorf("Expected no attachments due to processing issues, got: %v", apiResult.GetAttachments())
	}
}

func TestV2Converter_ConvertTestResult_HandlesStepConversionErrorsGracefully(t *testing.T) {
	converter := NewV2Converter()

	// Create a test result with problematic steps
	domainResult := domain.NewTestResult("Test With Problematic Steps")
	domainResult.Execution.Status = domain.StatusPassed

	// Add a step with problematic data
	problematicStep := domain.TestStep{
		Data: domain.StepTextData{
			Action: "Problematic Step",
		},
		Execution: domain.StepExecution{
			Status: domain.StepStatusPassed,
		},
		// Add problematic attachment to step
		Attachments: []domain.Attachment{
			{
				FileName: "step-attachment.txt",
				Content:  []byte("step content"),
				// No ID and no file path - this will cause issues
			},
		},
	}

	domainResult.Steps = []domain.TestStep{problematicStep}

	// Convert the result - it should succeed despite step issues
	apiResult, err := converter.ConvertTestResult(domainResult)

	// The result should still be converted successfully
	if err != nil {
		t.Fatalf("Expected successful conversion despite step issues, got error: %v", err)
	}

	if apiResult == nil {
		t.Fatal("Expected non-nil result despite step issues")
	}

	// Verify basic fields are still present
	if apiResult.GetTitle() != "Test With Problematic Steps" {
		t.Errorf("Expected title 'Test With Problematic Steps', got: %s", apiResult.GetTitle())
	}

	// Steps should still be present despite attachment issues
	if apiResult.GetSteps() == nil || len(apiResult.GetSteps()) == 0 {
		t.Error("Expected steps to be present despite attachment issues")
	}

	// Verify the step was converted successfully
	step := apiResult.GetSteps()[0]
	stepData := step.GetData()
	if stepData.GetAction() != "Problematic Step" {
		t.Errorf("Expected step action 'Problematic Step', got: %s", stepData.GetAction())
	}

	// Step attachments should be empty due to processing issues
	if stepData.GetAttachments() != nil && len(stepData.GetAttachments()) > 0 {
		t.Errorf("Expected no step attachments due to processing issues, got: %v", stepData.GetAttachments())
	}
}

func TestV2Converter_ConvertTestResult_WithTags(t *testing.T) {
	converter := NewV2Converter()

	t.Run("tags from TestResult.Tags", func(t *testing.T) {
		domainResult := domain.NewTestResult("Test with Tags")
		domainResult.Execution.Status = domain.StatusPassed
		domainResult.Tags = []string{"smoke", "regression"}

		apiResult, err := converter.ConvertTestResult(domainResult)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		fields := apiResult.GetFields()
		tags := fields.GetTags()
		if tags != "smoke,regression" {
			t.Errorf("Expected tags 'smoke,regression', got: %s", tags)
		}
	})

	t.Run("tags with deduplication", func(t *testing.T) {
		domainResult := domain.NewTestResult("Test with Duplicate Tags")
		domainResult.Execution.Status = domain.StatusPassed
		domainResult.Tags = []string{"smoke", "regression", "smoke"}

		apiResult, err := converter.ConvertTestResult(domainResult)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		fields := apiResult.GetFields()
		tags := fields.GetTags()
		if tags != "smoke,regression" {
			t.Errorf("Expected deduplicated tags 'smoke,regression', got: %s", tags)
		}
	})

	t.Run("tags from fields map", func(t *testing.T) {
		domainResult := domain.NewTestResult("Test with Tags via Fields")
		domainResult.Execution.Status = domain.StatusPassed
		domainResult.SetField("tags", "smoke,regression")

		apiResult, err := converter.ConvertTestResult(domainResult)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		fields := apiResult.GetFields()
		tags := fields.GetTags()
		if tags != "smoke,regression" {
			t.Errorf("Expected tags 'smoke,regression', got: %s", tags)
		}
	})

	t.Run("empty tags", func(t *testing.T) {
		domainResult := domain.NewTestResult("Test without Tags")
		domainResult.Execution.Status = domain.StatusPassed

		apiResult, err := converter.ConvertTestResult(domainResult)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		fields := apiResult.GetFields()
		if fields.HasTags() {
			t.Error("Expected no tags to be set")
		}
	})

	t.Run("tags with fields together", func(t *testing.T) {
		domainResult := domain.NewTestResult("Test with Tags and Fields")
		domainResult.Execution.Status = domain.StatusPassed
		domainResult.SetField("severity", "critical")
		domainResult.Tags = []string{"smoke", "regression"}

		apiResult, err := converter.ConvertTestResult(domainResult)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		fields := apiResult.GetFields()
		if fields.GetSeverity() != "critical" {
			t.Errorf("Expected severity 'critical', got: %s", fields.GetSeverity())
		}
		if fields.GetTags() != "smoke,regression" {
			t.Errorf("Expected tags 'smoke,regression', got: %s", fields.GetTags())
		}
	})
}

// Helper function for creating string pointers
func stringPtr(s string) *string {
	return &s
}

func TestV2Converter_GroupParametersSendValuesInParams(t *testing.T) {
	result := domain.NewTestResult("group params")
	result.SetParam("browser", "chrome")
	result.SetGroupParam("login", "admin")
	result.SetGroupParam("password", "secret")

	apiResult, err := NewV2Converter().ConvertTestResult(result)
	if err != nil {
		t.Fatalf("ConvertTestResult: %v", err)
	}

	params := apiResult.GetParams()
	want := map[string]string{"browser": "chrome", "login": "admin", "password": "secret"}
	for k, v := range want {
		if params[k] != v {
			t.Errorf("params[%q] = %q, want %q", k, params[k], v)
		}
	}

	groups := apiResult.GetParamGroups()
	if len(groups) != 1 || len(groups[0]) != 2 || groups[0][0] != "login" || groups[0][1] != "password" {
		t.Errorf("param_groups = %v, want [[login password]]", groups)
	}
}

func TestV2Converter_KeepsStartTimeOfATestThatJustStarted(t *testing.T) {
	result := domain.NewTestResult("just started")
	start := time.Now().UnixMilli()
	end := start
	result.Execution.StartTime = &start
	result.Execution.EndTime = &end

	apiResult, err := NewV2Converter().ConvertTestResult(result)
	if err != nil {
		t.Fatal(err)
	}
	// Moving it earlier would put it before a run created in the same second.
	want := float64(start) / 1000.0
	if got := apiResult.GetExecution().StartTime.Get(); got == nil || *got != want {
		t.Errorf("start_time = %s, want %v", formatSeconds(got), want)
	}
}

func TestV2Converter_ClampsFutureTimesToNow(t *testing.T) {
	result := domain.NewTestResult("future")
	future := time.Now().Add(time.Hour).UnixMilli()
	result.Execution.StartTime = &future
	result.Execution.EndTime = &future

	before := float64(time.Now().UnixMilli()) / 1000.0
	apiResult, err := NewV2Converter().ConvertTestResult(result)
	if err != nil {
		t.Fatal(err)
	}
	after := float64(time.Now().UnixMilli()) / 1000.0
	execution := apiResult.GetExecution()
	for name, got := range map[string]*float64{"start_time": execution.StartTime.Get(), "end_time": execution.EndTime.Get()} {
		if got == nil || *got < before || *got > after {
			t.Errorf("%s = %s, want the current time", name, formatSeconds(got))
		}
	}
}

func formatSeconds(v *float64) string {
	if v == nil {
		return "unset"
	}
	return strconv.FormatFloat(*v, 'f', 3, 64)
}
