package connectors

// Selection is applied only after a complete bounded observation. It is not a
// query pushdown and never allows a truncated dataset to become acceptable.
func selectRecords(rows []any, s Source) ([]any, error) {
	raw, exists := s["selection"]
	if !exists {
		return rows, nil
	}
	sel, ok := raw.(map[string]any)
	if !ok {
		return nil, ErrObservation
	}
	key, ok := sel["key"].(string)
	if !ok || key == "" {
		return nil, ErrObservation
	}
	values, ok := sel["values"].([]any)
	if !ok || len(values) == 0 || len(values) > MaxRows {
		return nil, ErrObservation
	}
	wanted := map[string]bool{}
	for _, v := range values {
		id, ok := v.(string)
		if !ok || id == "" || wanted[id] {
			return nil, ErrObservation
		}
		wanted[id] = true
	}
	seen := map[string]bool{}
	selected := []any{}
	for _, v := range rows {
		row, ok := v.(map[string]any)
		if !ok {
			return nil, ErrObservation
		}
		id, ok := row[key].(string)
		if !ok || id == "" || seen[id] {
			return nil, ErrObservation
		}
		seen[id] = true
		if wanted[id] {
			selected = append(selected, row)
		}
	}
	return selected, nil
}
