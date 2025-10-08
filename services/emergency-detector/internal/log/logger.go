package log

import (
	"fmt"
	"time"
)

func Info(service, event string, kv map[string]any) {
	kv["level"] = "INFO"
	kv["service"] = service
	kv["event"] = event
	if _, ok := kv["time"]; !ok {
		kv["time"] = time.Now().UTC().Format(time.RFC3339Nano)
	}
	fmt.Println(jsonLine(kv))
}

func Error(service, event string, err error, kv map[string]any) {
	kv["level"] = "ERROR"
	kv["service"] = service
	kv["event"] = event
	kv["error"] = err.Error()
	kv["time"] = time.Now().UTC().Format(time.RFC3339Nano)
	fmt.Println(jsonLine(kv))
}

func jsonLine(m map[string]any) string {
	b := make([]byte, 0, 256)
	b = append(b, '{')
	i := 0
	for k, v := range m {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, fmt.Sprintf("%q:%q", k, fmt.Sprintf("%v", v))...)
		i++
	}
	b = append(b, '}')
	return string(b)
}
