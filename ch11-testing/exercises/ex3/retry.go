package retry

import "time"

// Do は、f が成功するまで、10秒おきに3回まで試す
func Do(f func() error) error {
	var err error
	for i := range 3 {
		if i > 0 {
			time.Sleep(10 * time.Second)
		}
		if err = f(); err == nil {
			return nil
		}
	}
	return err
}
