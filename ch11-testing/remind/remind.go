package remind

import "fmt"

type Sender interface {
	Send(to, message string) error
}

// Remind は、全員に締め切りを知らせる
func Remind(s Sender, names []string) error {
	for _, name := range names {
		if err := s.Send(name, "明日が締め切りです"); err != nil {
			return fmt.Errorf("%sに送る: %w", name, err)
		}
	}
	return nil
}
