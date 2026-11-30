package llm

import (
	"encoding/json"
	"testing"

	"github.com/skrashevich/botmux/internal/models"
)

func TestExtractJSONObject(t *testing.T) {
	want := `{"target_bot_id": 2, "action": "forward", "reason": "billing"}`
	cases := map[string]string{
		"plain":       want,
		"whitespace":  "\n  " + want + "\n",
		"json fence":  "```json\n" + want + "\n```",
		"bare fence":  "```\n" + want + "\n```",
		"surrounding": "Here is the routing decision: " + want + " Hope that helps.",
	}
	for name, in := range cases {
		var res models.LLMRouteResult
		if err := json.Unmarshal([]byte(extractJSONObject(in)), &res); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if res.TargetBotID != 2 || res.Action != "forward" {
			t.Errorf("%s: got %+v", name, res)
		}
	}
	if got := extractJSONObject("no json here"); got != "no json here" {
		t.Errorf("unexpected change: %q", got)
	}
}
