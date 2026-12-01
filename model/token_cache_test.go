package model

import (
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCacheInitTokenWarmHitRefreshesTTLInsteadOfUsingRemainQuota(t *testing.T) {
	server := useUserCacheMiniRedis(t)
	previousSyncFrequency := common.SyncFrequency
	common.SyncFrequency = 120
	t.Cleanup(func() {
		common.SyncFrequency = previousSyncFrequency
	})

	token := Token{
		Id:               7,
		UserId:           11,
		Key:              "warm-cache-hit",
		Status:           common.TokenStatusEnabled,
		Name:             "first snapshot",
		RemainQuota:      0,
		UnlimitedQuota:   true,
		Group:            "default",
		AutoGroups:       `["auto"]`,
		RpmLimit:         common.GetPointer(600),
		ConcurrencyLimit: common.GetPointer(12),
	}

	result, err := cacheInitToken(token)
	require.NoError(t, err)
	require.Equal(t, 1, result)

	cacheKey := getTokenCacheKey(token.Key)
	assert.Equal(t, 120*time.Second, server.TTL(cacheKey))

	cached, err := cacheGetTokenByKey(token.Key)
	require.NoError(t, err)
	require.NotNil(t, cached.RpmLimit)
	require.NotNil(t, cached.ConcurrencyLimit)
	assert.Equal(t, 600, *cached.RpmLimit)
	assert.Equal(t, 12, *cached.ConcurrencyLimit)

	// A warm hit must only refresh the TTL of the live hash. The snapshot's
	// RemainQuota is 0 here: passing it as the EXPIRE argument would delete the
	// key immediately, and its Name must not overwrite the cached value.
	server.FastForward(30 * time.Second)
	stale := token
	stale.Name = "second snapshot"
	stale.RemainQuota = 0

	result, err = cacheInitToken(stale)
	require.NoError(t, err)
	require.Equal(t, 2, result)
	require.True(t, server.Exists(cacheKey), "warm hit must not expire the hash")
	assert.Equal(t, 120*time.Second, server.TTL(cacheKey))
	assert.Equal(t, "first snapshot", server.HGet(cacheKey, "Name"))
	assert.Equal(t, "0", server.HGet(cacheKey, "RemainQuota"))
}
