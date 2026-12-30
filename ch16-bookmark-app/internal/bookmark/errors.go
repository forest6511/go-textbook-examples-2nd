package bookmark

// #region errors
import (
	"errors"
	"strings"
)

// ErrNotFound は、指定した ID のブックマークが無いことを表す
var ErrNotFound = errors.New("ブックマークが見つかりません")

// InputError は、入力のどの項目が正しくないかを表す
type InputError struct {
	Field  string
	Reason string
}

func (e *InputError) Error() string {
	return e.Field + ": " + e.Reason
}

// #endregion

// #region validate
func (b Bookmark) Validate() error {
	if strings.TrimSpace(b.Title) == "" {
		return &InputError{Field: "title", Reason: "空です"}
	}
	if !strings.HasPrefix(b.URL, "https://") &&
		!strings.HasPrefix(b.URL, "http://") {
		return &InputError{
			Field:  "url",
			Reason: "http:// か https:// で始めてください",
		}
	}
	for _, tag := range b.Tags {
		f := strings.Fields(tag)
		if len(f) != 1 || f[0] != tag {
			return &InputError{
				Field: "tags", Reason: "空のタグか、空白が入っています",
			}
		}
	}
	return nil
}

// #endregion
