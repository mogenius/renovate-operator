package v1alpha1

import (
	"reflect"
	"testing"
)

func TestParseWebhookTriggerEvents(t *testing.T) {
	tests := []struct {
		value   string
		want    WebhookTriggerEvents
		wantErr bool
	}{
		{value: "", want: DefaultWebhookTriggerEvents()},
		{value: `{}`, want: WebhookTriggerEvents{}},
		{value: `{"pullRequest":["edited","merged"],"issues":["edited"]}`, want: WebhookTriggerEvents{
			PullRequest: []PullRequestTriggerEvent{PullRequestEdited, PullRequestMerged},
			Issues:      []IssueTriggerEvent{IssueEdited},
		}},
		{value: `{"pullRequest":["pushed"]}`, wantErr: true},
		{value: `{"issues":["merged"]}`, wantErr: true},
		{value: `{"push":["defaultBranch"]}`, want: WebhookTriggerEvents{
			Push: []PushTriggerEvent{PushDefaultBranch},
		}},
		{value: `{"push":["anyBranch"]}`, wantErr: true},
		{value: `{"checkSuite":["succeeded"]}`, want: WebhookTriggerEvents{
			CheckSuite: []CheckSuiteTriggerEvent{CheckSuiteSucceeded},
		}},
		{value: `{"checkSuite":["failed"]}`, wantErr: true},
		{value: `pullRequest.merged`, wantErr: true},
		{value: `null`, wantErr: true},
		{value: `{"pullRequest":["edited"]} junk`, wantErr: true},
		{value: `{} {}`, wantErr: true},
	}
	if len(DefaultWebhookTriggerEvents().Push) != 0 {
		t.Error("push must stay opt-in: the default changes the subscription of every managed hook")
	}
	if len(DefaultWebhookTriggerEvents().CheckSuite) != 0 {
		t.Error("checkSuite must stay opt-in: the default changes the subscription of every managed hook")
	}
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			got, err := ParseWebhookTriggerEvents(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
