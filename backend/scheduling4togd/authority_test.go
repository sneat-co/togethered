package scheduling4togd

import (
	"context"
	"testing"

	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

// TestInProcessAuthorityDrivesFullSchedulingLoop proves the co-located host
// authority authorizes the complete request -> confirm -> authorize loop. No
// cross-service proof is required: the caller is the trusted in-process host
// and the acting user was authorized upstream at the API, so both Authority
// methods return nil and the durable scheduling loop completes.
func TestInProcessAuthorityDrivesFullSchedulingLoop(t *testing.T) {
	service, err := NewService(sneatcoretesting.NewMemoryDB(), NewInProcessAuthority())
	if err != nil {
		t.Fatalf("NewService with InProcessAuthority: %v", err)
	}
	ctx := context.Background()
	request := validRequest()

	requestID, err := service.CreateSchedulingRequest(ctx, request)
	if err != nil {
		t.Fatalf("CreateSchedulingRequest: %v", err)
	}

	evidence := evidenceFor(request, requestID)
	if err := service.RecordScheduleConfirmation(ctx, evidence); err != nil {
		t.Fatalf("RecordScheduleConfirmation: %v", err)
	}

	if err := service.AuthorizeScheduleConfirmation(ctx, evidence.ConfirmationAuthorization); err != nil {
		t.Fatalf("AuthorizeScheduleConfirmation: %v", err)
	}
}
