package health

import "testing"

func TestCheck(t *testing.T) {
	st := Check("Port_Forward_Manager")
	if !st.Healthy {
		t.Fatal("expected healthy status")
	}
}
