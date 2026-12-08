package link

import (
	"context"
	"fmt"
	"testing"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store"
)

func TestCreateBatch(t *testing.T) {
	s, _, _ := setup(t)
	ctx := t.Context()
	alias, bad := "promo", "a!"
	got, err := s.CreateBatch(ctx, who, "g", []CreateRequest{
		{TargetURL: "https://example.com/1"},
		{TargetURL: "https://example.com/2", Code: &alias},
		{TargetURL: "ftp://example.com"},
		{TargetURL: "https://example.com/3", Code: &alias}, // 같은 요청 안의 중복
		{TargetURL: "https://example.com/4", Code: &bad},
		{TargetURL: "https://s.test/x"},
		{TargetURL: "https://example.com/5"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []model.ErrorCode{"", "", model.CodeInvalidTargetURL, model.CodeCodeAlreadyUsed,
		model.CodeInvalidCode, model.CodeInvalidTargetURL, ""}
	for i, r := range got {
		var code model.ErrorCode
		if r.Err != nil {
			code = r.Err.Code
		}
		if code != want[i] || (code == "" && r.Created.ShortURL == "") {
			t.Fatalf("item %d: %v %v", i, r.Err, r.Created.ShortURL)
		}
	}
	page, err := s.List(ctx, who, ListRequest{})
	if err != nil || len(page.Links) != 3 {
		t.Fatalf("saved: %d %v", len(page.Links), err)
	}
	for _, n := range []int{0, MaxBatch + 1} {
		_, err := s.CreateBatch(ctx, who, "g", make([]CreateRequest, n))
		wantCode(t, err, model.CodeBadRequest)
	}
	_, err = s.CreateBatch(ctx, who, "none", []CreateRequest{{TargetURL: "https://example.com"}})
	wantCode(t, err, model.CodePermissionDenied)
}

func TestAllowedDomains(t *testing.T) {
	s, _, repo := setup(t)
	ctx := t.Context()
	alias := "doc"
	made, err := s.Create(ctx, who, CreateRequest{GroupID: "g", TargetURL: "https://other.test/a", Code: &alias})
	if err != nil {
		t.Fatal(err)
	}
	err = repo.Write(ctx, func(ctx context.Context, tx store.Tx) error {
		site, err := tx.GetSite(ctx, "s")
		if err != nil {
			return err
		}
		site.AllowedDomains = []string{"example.com"}
		return tx.UpdateSite(ctx, site)
	})
	if err != nil {
		t.Fatal(err)
	}
	for i, target := range []string{"https://example.com", "https://A.B.Example.COM./x", "http://example.com:8443/y"} {
		if _, err := s.Create(ctx, who, CreateRequest{GroupID: "g", TargetURL: target}); err != nil {
			t.Fatal(i, err)
		}
	}
	for _, target := range []string{"https://badexample.com", "https://example.com.evil.test", "https://other.test/?u=example.com"} {
		_, err := s.Create(ctx, who, CreateRequest{GroupID: "g", TargetURL: target})
		wantCode(t, err, model.CodeDomainNotAllowed)
	}
	_, err = s.UpdateTarget(ctx, who, made.LinkID, "https://other.test/b")
	wantCode(t, err, model.CodeDomainNotAllowed)
	if _, err := s.UpdateTarget(ctx, who, made.LinkID, "https://www.example.com/b"); err != nil {
		t.Fatal(err)
	}
	// 1,000건 (NFR-P4 : 5초 이하)
	reqs := make([]CreateRequest, MaxBatch)
	for i := range reqs {
		reqs[i].TargetURL = fmt.Sprintf("https://example.com/n/%d", i)
	}
	got, err := s.CreateBatch(ctx, who, "g", reqs)
	if err != nil || len(got) != MaxBatch || got[MaxBatch-1].Err != nil {
		t.Fatal(err)
	}
}
