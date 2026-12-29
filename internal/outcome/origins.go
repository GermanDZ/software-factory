package outcome

import "github.com/GermanDZ/software-factory/internal/items"

// Origins counts where the outcomes' items came from (T-131): an item
// naming a study finding (`finding:`), else one naming an issue (`issue:`),
// else neither. An item naming both counts once, as a finding, so the three
// sum to the rows counted.
type Origins struct {
	Issue   int `json:"issue"`
	Finding int `json:"finding"`
	Neither int `json:"neither"`
}

// CountOrigins counts the origins of rows, reading each row's item in its
// (the base's copies, which Rows selected the rows from). A row whose item
// is missing from its counts as neither.
func CountOrigins(rows []Row, its map[string]items.Item) Origins {
	var o Origins
	for _, r := range rows {
		it, ok := its[r.ID]
		switch {
		case ok && it.Finding != "":
			o.Finding++
		case ok && it.Issue != 0:
			o.Issue++
		default:
			o.Neither++
		}
	}
	return o
}
