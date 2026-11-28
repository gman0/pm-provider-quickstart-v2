package wildwest

import (
	"context"

	platformmesh "github.com/gman0/provider-quickstart-v2/pkg/portal/platform-mesh"
)

// CascadeDeleteUser deletes every AccessIdentity owned by the given
// portal user. The access-sdk cascades each identity's Accesses and
// their kubeconfig Secrets via OwnerReferences, so only the identities
// need to be deleted explicitly here.
func CascadeDeleteUser(ctx context.Context, k *platformmesh.Client, userID string) error {
	identities, err := k.ListIdentities(ctx, userID)
	if err != nil {
		return err
	}
	for _, id := range identities {
		if err := k.DeleteIdentity(ctx, id.Name); err != nil {
			return err
		}
	}
	return nil
}
