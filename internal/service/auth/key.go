// Package auth 는 API 키 확인과 관리자 비밀번호·세션을 맡는다.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"sync"
	"time"

	"github.com/rcnd-labs/rcnd-common/clocks"

	"github.com/gtcheols/rcnd-zzul/internal/base/model"
	"github.com/gtcheols/rcnd-zzul/internal/repository"
	"github.com/gtcheols/rcnd-zzul/internal/repository/store"
)

const keyPrefix = "zz_"

// NewKey 는 새 API 키의 원문과 저장할 해시를 만든다.
func NewKey() (token string, hash []byte) {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // crypto/rand.Read 는 실패하지 않는다
	token = keyPrefix + base64.RawURLEncoding.EncodeToString(b)
	return token, hashKey(token)
}

// 키는 충분히 긴 난수이므로 빠른 해시로 저장한다.
func hashKey(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

// Keys 는 API 키를 확인하고 마지막 사용 시각을 모은다. 폐기를 즉시 적용하기 위해 매번 DB 를 읽는다.
type Keys struct {
	repo *repository.Repository
	clk  clocks.Clock

	mu   sync.Mutex
	used map[string]time.Time // 아직 반영하지 않은 key_id → 마지막 사용 시각
}

// NewKeys 는 Keys 를 만든다.
func NewKeys(repo *repository.Repository, clk clocks.Clock) *Keys {
	return &Keys{repo: repo, clk: clk, used: map[string]time.Time{}}
}

// Authenticate 는 원문에 해당하는 유효한 키를 돌려준다.
func (k *Keys) Authenticate(ctx context.Context, token string) (model.APIKey, error) {
	invalid := model.NewError(model.CodeAPIKeyInvalid, "api key is missing or invalid", nil)
	if token == "" {
		return model.APIKey{}, invalid
	}
	var key model.APIKey
	err := k.repo.Read(ctx, func(ctx context.Context, r store.Reader) (err error) {
		key, err = r.GetKeyByHash(ctx, hashKey(token))
		return err
	})
	if errors.Is(err, model.ErrNotFound) || (err == nil && !key.RevokedAt.IsZero()) {
		return model.APIKey{}, invalid
	}
	if err == nil {
		k.mu.Lock()
		k.used[key.KeyID] = k.clk.Now().UTC().Truncate(time.Second)
		k.mu.Unlock()
	}
	return key, err
}

// Flush 는 모은 마지막 사용 시각을 저장한다. 실패하면 다음에 다시 시도한다.
func (k *Keys) Flush(ctx context.Context) error {
	k.mu.Lock()
	used := k.used
	k.used = map[string]time.Time{}
	k.mu.Unlock()
	if len(used) == 0 {
		return nil
	}
	err := k.repo.Write(ctx, func(ctx context.Context, tx store.Tx) error {
		for id, at := range used {
			if err := tx.TouchKey(ctx, id, at); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		k.mu.Lock()
		for id, at := range used {
			if k.used[id].Before(at) {
				k.used[id] = at
			}
		}
		k.mu.Unlock()
	}
	return err
}
