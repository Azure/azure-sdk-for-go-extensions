package errors

import (
	"reflect"
	"testing"
)

func TestParseVMSizeUnavailableInHardwareClustersError(t *testing.T) {
	tests := []struct {
		name        string
		code        string
		message     string
		wantVMSizes []string
	}{
		{
			name:        "exact error",
			code:        "InvalidParameter",
			message:     "The requested VM size 'Standard_D4als_v6' is not available in the hardware clusters the VM can be allocated in.",
			wantVMSizes: []string{"Standard_D4als_v6"},
		},
		{
			name:        "available sizes suffix",
			code:        "InvalidParameter",
			message:     "The requested VM size 'Standard_D4als_v6' is not available in the hardware clusters the VM can be allocated in. The sizes available are: .",
			wantVMSizes: []string{"Standard_D4als_v6"},
		},
		{
			name:        "mixed messages return only the size from the hardware-cluster sentence",
			code:        "InvalidParameter",
			message:     "The requested VM size 'Standard_D2s_v3' uses an unsupported disk. The requested VM size 'Standard_D4als_v6' is not available in the hardware clusters the VM can be allocated in.",
			wantVMSizes: []string{"Standard_D4als_v6"},
		},
		{
			name:        "multiple hardware-cluster sentences return every size",
			code:        "InvalidParameter",
			message:     "The requested VM size 'Standard_D2s_v3' is not available in the hardware clusters the VM can be allocated in. The requested VM size 'Standard_D4als_v6' is not available in the hardware clusters the VM can be allocated in.",
			wantVMSizes: []string{"Standard_D2s_v3", "Standard_D4als_v6"},
		},
		{
			name:        "message comparison is case insensitive",
			code:        "InvalidParameter",
			message:     "THE REQUESTED VM SIZE 'Standard_D4als_v6' IS NOT AVAILABLE IN THE HARDWARE CLUSTERS THE VM CAN BE ALLOCATED IN.",
			wantVMSizes: []string{"Standard_D4als_v6"},
		},
		{
			name:    "sentence prefix is not enough",
			code:    "InvalidParameter",
			message: "The requested VM size 'Standard_D4als_v6' is not available in the hardware clusters the VM can be allocated indirectly.",
		},
		{
			name:    "sentence start embedded in another word is not matched",
			code:    "InvalidParameter",
			message: "Breathe requested VM size 'Standard_D4als_v6' is not available in the hardware clusters the VM can be allocated in.",
		},
		{
			name:    "period without a sentence boundary is not matched",
			code:    "InvalidParameter",
			message: "The requested VM size 'Standard_D4als_v6' is not available in the hardware clusters the VM can be allocated in.example",
		},
		{
			name:    "wrong code",
			code:    "BadRequest",
			message: "The requested VM size 'Standard_D4als_v6' is not available in the hardware clusters the VM can be allocated in.",
		},
		{
			name:    "unrelated InvalidParameter",
			code:    "InvalidParameter",
			message: "The selected VM size does not support the requested disk configuration.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseVMSizeUnavailableInHardwareClustersError(tt.code, tt.message)
			if !reflect.DeepEqual(got, tt.wantVMSizes) {
				t.Fatalf("ParseVMSizeUnavailableInHardwareClustersError() = %v, want %v", got, tt.wantVMSizes)
			}
		})
	}
}
