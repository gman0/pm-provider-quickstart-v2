package wildwest

import (
	"context"
	"time"

	platformmesh "github.com/gman0/provider-quickstart-v2/pkg/portal/platform-mesh"
)

// RotateIdentityToken triggers access-token rotation on the given
// AccessIdentity by deleting its owned Secret, then polls for the
// newly-minted Secret and returns the fresh access token string.
func RotateIdentityToken(ctx context.Context, k *platformmesh.Client, identityName string, timeout time.Duration) (string, error) {
	if err := k.DeleteAccessTokenSecret(ctx, identityName); err != nil {
		return "", err
	}
	return k.FetchToken(ctx, identityName, timeout)
}
