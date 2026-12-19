package app_test

import (
	"context"
	"encoding/json"
	"testing"

	"partygames/internal/domain"
)

// Kara Bayrak rematches: roles stay random (repeats still happen) but last
// game's Karasakal is Karasakal again clearly less often than 1 in 5, and
// over many games everyone gets the role about equally.
func TestKaraBayrakFairDeal(t *testing.T) {
	ctx := context.Background()
	kCount := map[string]int{}
	repeatK, games := 0, 0
	for room := 0; room < 50; room++ {
		svc, _, _, _ := newSvc()
		host := user("h")
		code, _ := svc.Create(ctx, host, "kara-bayrak")
		us := []domain.User{host, user("a"), user("b"), user("c"), user("d")}
		for _, u := range us {
			if err := svc.Enter(ctx, u, code); err != nil {
				t.Fatal(err)
			}
		}
		prevK := ""
		for g := 0; g < 40; g++ {
			if err := svc.Start(ctx, host.ID, code); err != nil {
				t.Fatal(err)
			}
			k := ""
			for _, u := range us {
				v, _ := svc.View(ctx, u.ID, code)
				b, _ := json.Marshal(v.Game)
				var gv struct {
					MyRole string `json:"myRole"`
				}
				_ = json.Unmarshal(b, &gv)
				if gv.MyRole == "karasakal" {
					k = string(u.ID)
				}
			}
			kCount[k]++
			if prevK != "" {
				games++
				if k == prevK {
					repeatK++
				}
			}
			prevK = k
			_ = svc.BackToLobby(ctx, host.ID, code)
		}
	}
	rate := float64(repeatK) / float64(games)
	t.Logf("same Karasakal as last game: %.3f (pure random 0.200); counts %v", rate, kCount)
	if rate < 0.03 || rate > 0.14 {
		t.Fatalf("repeat rate %.3f outside 0.03–0.14", rate)
	}
	for id, c := range kCount {
		if c < 340 || c > 460 {
			t.Fatalf("%s was Karasakal %d/2000 times, want ~400", id, c)
		}
	}
}

// The moderator (host) can redeal mid-game; nobody else can.
func TestRestartMidGame(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := newSvc()
	host := user("h")
	code, _ := svc.Create(ctx, host, "kara-bayrak")
	for _, u := range []domain.User{host, user("a"), user("b"), user("c"), user("d")} {
		if err := svc.Enter(ctx, u, code); err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.Start(ctx, host.ID, code); err != nil {
		t.Fatal(err)
	}
	if err := svc.Start(ctx, host.ID, code); err == nil {
		t.Fatal("plain start must still refuse a running game")
	}
	if err := svc.Restart(ctx, "a", code); err == nil {
		t.Fatal("only the moderator may redeal")
	}
	before, _ := svc.View(ctx, host.ID, code)
	if err := svc.Restart(ctx, host.ID, code); err != nil {
		t.Fatal(err)
	}
	after, _ := svc.View(ctx, host.ID, code)
	if after.Phase != domain.PhasePlaying || after.GameNo != before.GameNo+1 {
		t.Fatalf("phase=%s gameNo %d→%d", after.Phase, before.GameNo, after.GameNo)
	}
}
