package main

import (
	"context"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func marketFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("../ios/VaoPush/VaoPushTests/Fixtures/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestMarketLayoutPublicationRisk(t *testing.T) {
	state := marketFixture(t, "market-state")
	if _, err := validateState(state); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"market-v10", "market-v11", "market-sections"} {
		t.Run(name, func(t *testing.T) {
			design, err := validateDesign(marketFixture(t, name))
			if err != nil {
				t.Fatal(err)
			}
			if err := validateDesignBindings(design, state); err != nil {
				t.Fatal(err)
			}
			report := inspectPublication(design, nil, state)
			if report.Ready != (name != "market-v10") {
				t.Fatalf("unexpected publication report: %+v", report.Warnings)
			}
			if name != "market-v10" {
				return
			}
			matched := false
			for _, warning := range report.Warnings {
				if warning.Severity != "error" {
					continue
				}
				if warning.Code != "fixed_text_overflow" || warning.Node != "row_value" ||
					warning.Family != "large" || warning.Representation != 3 {
					t.Fatalf("incorrect blocker: %+v", warning)
				}
				matched = true
			}
			if !matched {
				t.Fatal("no inherited large layout blocker")
			}
			withoutSamples := inspectPublication(design, nil, []byte(`{"fields":{},"items":[]}`))
			for _, r := range withoutSamples.Warnings {
				if r.Code == "fixed_text_overflow" {
					t.Fatal("a missing sample must not be treated as proven overflow")
				}
			}
		})
	}
}

func TestMarketOverflowHardGateAndCompatibility(t *testing.T) {
	f := setup(t)
	source := f.cardSource(t)
	state := marketFixture(t, "market-state")
	pathToData := strings.TrimPrefix(source["data_url"].(string), f.a.cfg.PublicURL)
	result(t, f.request("PUT", pathToData, json.RawMessage(state), "", nil), 202)
	card := result(t, f.request("POST", "/v1/cards", map[string]any{
		"source_id": source["id"], "design": json.RawMessage(marketFixture(t, "market-v10")),
	}, "web", nil), 200)
	cid := card["id"].(string)
	path := "/v1/cards/" + cid
	count := func() (int, int) {
		t.Helper()
		var revision, queued int
		err := f.a.db.QueryRow(context.Background(), "SELECT revision, (SELECT count(*) FROM outbox) FROM card_templates WHERE id=$1", cid).Scan(&revision, &queued)
		if err != nil {
			t.Fatal(err)
		}
		return revision, queued
	}
	headers := map[string]string{"If-Match": `"draft-1"`}
	check := result(t, f.request("GET", path+"/publication-check", nil, "web", headers), 200)
	if check["ready"] != false {
		t.Fatal("unsafe draft passed preflight")
	}
	rev, queued := count()
	publish := f.request("POST", path+"/publish", map[string]any{}, "web", headers)
	if publish.Code != 422 || !strings.Contains(publish.Body.String(), "fixed_text_overflow") {
		t.Fatalf("unguarded publication: %d %s", publish.Code, publish.Body.String())
	}
	if nrev, nqueued := count(); nrev != rev || nqueued != queued {
		t.Fatal("blocked publish changed revision or outbox")
	}
	result(t, f.request("PUT", path, map[string]any{"design": json.RawMessage(marketFixture(t, "market-v11"))}, "web", headers), 200)
	headers["If-Match"] = `"draft-2"`
	check = result(t, f.request("GET", path+"/publication-check", nil, "web", headers), 200)
	if check["ready"] != true {
		t.Fatalf("v11 rejected: %+v", check)
	}
	headers["X-Vao-Publication-Check"] = check["confirmation_token"].(string)
	var changed State
	if err := json.Unmarshal(state, &changed); err != nil {
		t.Fatal(err)
	}
	changed.Source = stamp(time.Now().UTC())
	result(t, f.request("PUT", pathToData, changed, "", nil), 202)
	if f.request("POST", path+"/publish", map[string]any{}, "web", headers).Code != 412 {
		t.Fatal("changed source after check did not invalidate the token")
	}
	delete(headers, "X-Vao-Publication-Check")
	result(t, f.request("POST", path+"/publish", map[string]any{}, "web", headers), 200)
	result(t, f.request("PUT", path, map[string]any{"design": json.RawMessage(marketFixture(t, "market-sections"))}, "web", headers), 200)
	result(t, f.request("POST", path+"/publish", map[string]any{}, "web", map[string]string{"If-Match": `"draft-3"`}), 200)

	device := f.automatic(t, "Market compatibility fixture")
	code := result(t, f.request("POST", path+"/codes", map[string]any{}, "web", nil), 200)["code"]
	result(t, f.request("POST", "/v1/cards/redeem", map[string]any{"code": code}, device["device_token"].(string), nil), 200)
	responses := map[string]any{}
	for _, schema := range []string{"1", "2", "3"} {
		data := result(t, f.request("GET", "/v1/card-subscriptions/"+cid, nil, device["read_token"].(string),
			map[string]string{"X-Vao-Card-Schema": schema}), 200)
		responses[schema] = data
		design, err := validateDesign(canonical(data["design"]))
		if err != nil || schema != strconv.Itoa(design.Version) {
			t.Fatalf("invalid projection %s: %v", schema, err)
		}
		snapshot := data["snapshot"].(map[string]any)["state"].(map[string]any)
		if snapshot["schema_version"] != float64(1) || data["revision"] != "2" {
			t.Fatal("snapshot schema or publication revision changed")
		}
	}
	if path := os.Getenv("VAO_TEST_COMPAT_EXPORT"); path != "" {
		if err := os.WriteFile(path, canonical(responses), 0600); err != nil {
			t.Fatal(err)
		}
	}
}
