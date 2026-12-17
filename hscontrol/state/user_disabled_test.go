package state

import (
	"testing"
	"time"

	"github.com/blackhiden/headscale/hscontrol/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetUserDisabledSuspendsUserAndExpiresNodes(t *testing.T) {
	s := newRetagTestState(t)
	user := s.CreateUserForTest("disabled-user")
	node := s.CreateRegisteredNodeForTest(user, "laptop")
	s.PutNodeInStoreForTest(*node)

	key, err := s.CreatePreAuthKey(user.TypedID(), false, false, nil, nil)
	require.NoError(t, err)

	now := time.Now()
	disabled, changes, err := s.SetUserDisabled(types.UserID(user.ID), true)
	require.NoError(t, err)
	assert.True(t, disabled.Disabled)
	assert.NotEmpty(t, changes)

	stored, err := s.GetUserByID(types.UserID(user.ID))
	require.NoError(t, err)
	assert.True(t, stored.Disabled)

	nv, ok := s.GetNodeByID(node.ID)
	require.True(t, ok)
	assert.True(t, nv.IsExpired())
	assert.False(t, nv.KeyExpiryDisabled())
	expiry, ok := nv.Expiry().GetOk()
	require.True(t, ok)
	assert.WithinDuration(t, now, expiry, 5*time.Second)

	row, err := s.DB().GetNodeByID(node.ID)
	require.NoError(t, err)
	require.NotNil(t, row.Expiry)
	assert.False(t, row.KeyExpiryDisabled)
	assert.True(t, row.IsExpired())

	_, err = s.CreatePreAuthKey(user.TypedID(), false, false, nil, nil)
	assert.ErrorIs(t, err, types.ErrUserDisabled)

	_, err = registerWithKey(s, key.Key)
	assert.ErrorIs(t, err, types.ErrUserDisabled)

	enabled, _, err := s.SetUserDisabled(types.UserID(user.ID), false)
	require.NoError(t, err)
	assert.False(t, enabled.Disabled)

	nv, ok = s.GetNodeByID(node.ID)
	require.True(t, ok)
	assert.True(t, nv.IsExpired(), "enabling a user does not revive expired nodes")

	// A fresh node registration works again once the user is enabled.
	_, err = registerWithKey(s, key.Key)
	require.NoError(t, err)
}
