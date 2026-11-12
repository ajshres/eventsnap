package uploads

import "context"

const finishedPageSize = 200

// ListFinished returns every ready and hidden upload of the tenant's event, newest first.
func (s *Service) ListFinished(ctx context.Context, tenantID, eventID string) ([]Upload, error) {
	var all []Upload
	var after ListCursor
	for {
		page, err := s.repo.ListReady(ctx, tenantID, eventID, "", after, finishedPageSize)
		if err != nil {
			return nil, err
		}
		all = append(all, page...)
		if len(page) < finishedPageSize {
			return all, nil
		}
		last := page[len(page)-1]
		after = ListCursor{CreatedAt: last.CreatedAt, ID: last.ID}
	}
}
