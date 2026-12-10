package uploads

import (
	"context"

	"eventsnap/api/internal/apperr"
)

// ListByIDs returns the uploads of the tenant's event among ids, in any status.
// Unknown ids and uploads of another event or tenant are left out.
func (s *Service) ListByIDs(ctx context.Context, tenantID, eventID string, ids []string) ([]Upload, error) {
	var out []Upload
	for _, id := range ids {
		u, err := s.repo.Get(ctx, eventID, id)
		if apperr.CodeOf(err) == apperr.NotFound {
			continue
		}
		if err != nil {
			return nil, err
		}
		if u.TenantID == tenantID {
			out = append(out, u)
		}
	}
	return out, nil
}
