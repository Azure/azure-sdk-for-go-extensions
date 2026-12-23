package errors

import "testing"

func TestVMSizeUnavailableInHardwareClustersMatchers(t *testing.T) {
	tests := []struct {
		name      string
		code      string
		message   string
		vmSize    string
		want      bool
		wantMatch bool
	}{
		{
			name:      "exact error",
			code:      "InvalidParameter",
			message:   "The requested VM size 'Standard_D4als_v6' is not available in the hardware clusters the VM can be allocated in.",
			vmSize:    "Standard_D4als_v6",
			want:      true,
			wantMatch: true,
		},
		{
			name:      "available sizes suffix",
			code:      "InvalidParameter",
			message:   "The requested VM size 'Standard_D4als_v6' is not available in the hardware clusters the VM can be allocated in. The sizes available are: .",
			vmSize:    "Standard_D4als_v6",
			want:      true,
			wantMatch: true,
		},
		{
			name:      "error names another size",
			code:      "InvalidParameter",
			message:   "The requested VM size 'Standard_D4als_v6' is not available in the hardware clusters the VM can be allocated in.",
			vmSize:    "Standard_D2s_v3",
			wantMatch: true,
		},
		{
			name:      "unrelated mention of attempted size does not combine with another unavailable size",
			code:      "InvalidParameter",
			message:   "The requested VM size 'Standard_D2s_v3' uses an unsupported disk. The requested VM size 'Standard_D4als_v6' is not available in the hardware clusters the VM can be allocated in.",
			vmSize:    "Standard_D2s_v3",
			wantMatch: true,
		},
		{
			name:    "prefix and term from separate details do not combine",
			code:    "InvalidParameter",
			message: "The requested VM size 'Standard_D4als_v6' uses an unsupported disk. Another request is not available in the hardware clusters the VM can be allocated in.",
			vmSize:  "Standard_D4als_v6",
		},
		{
			name:    "sentence prefix is not enough",
			code:    "InvalidParameter",
			message: "The requested VM size 'Standard_D4als_v6' is not available in the hardware clusters the VM can be allocated indirectly.",
			vmSize:  "Standard_D4als_v6",
		},
		{
			name:    "canonical term without requested VM size prefix is not enough",
			code:    "InvalidParameter",
			message: "A VM is not available in the hardware clusters the VM can be allocated in.",
			vmSize:  "Standard_D4als_v6",
		},
		{
			name:    "wrong code",
			code:    "BadRequest",
			message: "The requested VM size 'Standard_D4als_v6' is not available in the hardware clusters the VM can be allocated in.",
			vmSize:  "Standard_D4als_v6",
		},
		{
			name:    "unrelated InvalidParameter",
			code:    "InvalidParameter",
			message: "The selected VM size does not support the requested disk configuration.",
			vmSize:  "Standard_D4als_v6",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsVMSizeUnavailableInHardwareClustersError(tt.code, tt.message); got != tt.wantMatch {
				t.Fatalf("IsVMSizeUnavailableInHardwareClustersError() = %t, want %t", got, tt.wantMatch)
			}
			if got := VMSizeUnavailableInHardwareClustersErrorNamesVMSize(tt.code, tt.message, tt.vmSize); got != tt.want {
				t.Fatalf("VMSizeUnavailableInHardwareClustersErrorNamesVMSize() = %t, want %t", got, tt.want)
			}
		})
	}
}
