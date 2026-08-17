package store

import (
	"testing"

	"dispatch.ejinabanner/internal/domain"
)

func TestInspectionPlanReadIsIsolatedFromStoredOrder(t *testing.T) {
	st, err := New("")
	if err != nil {
		t.Fatal(err)
	}
	st.PutPlan(domain.InspectionPlan{
		ID:         "plan-1",
		CabinOrder: []string{"cabin-1", "cabin-2", "cabin-3"},
	})

	first, ok := st.GetPlan("plan-1")
	if !ok {
		t.Fatal("stored plan not found")
	}
	first.CabinOrder[0] = "changed-by-caller"

	again, ok := st.GetPlan("plan-1")
	if !ok {
		t.Fatal("stored plan not found on second read")
	}
	if again.CabinOrder[0] != "cabin-1" {
		t.Fatalf("stored cabin order changed through a read result: %v", again.CabinOrder)
	}
}
