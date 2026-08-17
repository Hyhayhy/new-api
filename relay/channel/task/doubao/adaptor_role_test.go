package doubao

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
)

func TestConvertToRequestPayloadPreservesRole(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{
		Model:  "seedance-2-5",
		Prompt: "一个女孩在花园里奔跑",
		Metadata: map[string]interface{}{
			"content": []interface{}{
				map[string]interface{}{
					"type":      "image_url",
					"image_url": map[string]interface{}{"url": "https://example.com/first.png"},
					"role":      "first_frame",
				},
				map[string]interface{}{
					"type":      "image_url",
					"image_url": map[string]interface{}{"url": "https://example.com/ref1.png"},
					"role":      "reference_image",
				},
				map[string]interface{}{
					"type":      "image_url",
					"image_url": map[string]interface{}{"url": "https://example.com/ref2.png"},
					"role":      "reference_image",
				},
				map[string]interface{}{
					"type":      "image_url",
					"image_url": map[string]interface{}{"url": "https://example.com/last.png"},
					"role":      "last_frame",
				},
			},
		},
	}

	a := &TaskAdaptor{}
	payload, err := a.convertToRequestPayload(req)
	if err != nil {
		t.Fatalf("convertToRequestPayload failed: %v", err)
	}

	out, _ := common.Marshal(payload)
	t.Logf("final upstream payload:\n%s", string(out))

	if len(payload.Content) != 5 {
		t.Fatalf("expected 5 content items (4 images + 1 text), got %d", len(payload.Content))
	}
	for i, item := range payload.Content {
		t.Logf("content[%d]: type=%q role=%q url=%v text=%q", i, item.Type, item.Role, item.ImageURL, item.Text)
	}

	if payload.Content[1].Role != "reference_image" {
		t.Fatalf("content[1] role = %q, want reference_image", payload.Content[1].Role)
	}
	if payload.Content[2].Role != "reference_image" {
		t.Fatalf("content[2] role = %q, want reference_image", payload.Content[2].Role)
	}
	if payload.Content[0].Role != "first_frame" {
		t.Fatalf("content[0] role = %q, want first_frame", payload.Content[0].Role)
	}
	if payload.Content[3].Role != "last_frame" {
		t.Fatalf("content[3] role = %q, want last_frame", payload.Content[3].Role)
	}
	if payload.Content[4].Type != "text" {
		t.Fatalf("content[4] type = %q, want text", payload.Content[4].Type)
	}
}
