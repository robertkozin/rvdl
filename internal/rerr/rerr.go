package rerr

import (
	"errors"
	"fmt"
	"iter"
	"log/slog"
	"strconv"
	"strings"
)

type Error struct {
	Err  error
	Msg  string
	Args []any
}

func (e *Error) Error() string {
	if e.Err == nil {
		return e.Msg
	}
	return e.Msg + ": " + e.Err.Error()
}

func (e *Error) Unwrap() error {
	return e.Err
}

func Wrapf(err error, format string, args ...interface{}) error {
	return nil
}

func Wrap(err error, msg string, args ...any) error {
	if err == nil {
		return nil
	}
	return &Error{err, msg, args}
}

func New(msg string, args ...any) error {
	return &Error{nil, msg, args}
}

func All(err error) iter.Seq[*Error] {
	return func(yield func(*Error) bool) {
		for err != nil {
			if rerr, ok := err.(*Error); ok {
				if !yield(rerr) {
					return
				}
				err = rerr.Err
			} else {
				err = errors.Unwrap(err)
			}
		}
	}
}

func FirstIntTagOr(err error, key string, or int) int {
	val, ok := FirstTag(err, key)
	if !ok {
		return or
	}
	return int(val.Int64())
}

func FirstTag(err error, key string) (value slog.Value, ok bool) {
	var attr slog.Attr
	for rerr := range All(err) {
		for _, arg := range rerr.Args {
			if attr, ok = arg.(slog.Attr); ok {
				if attr.Key == key {
					value = attr.Value
				}
			}
		}
	}

	return value, false
}

func LastTag(err error, key string) (value slog.Value, ok bool) {
	var attr slog.Attr
	for rerr := range All(err) {
		for _, arg := range rerr.Args {
			if attr, ok = arg.(slog.Attr); ok {
				if attr.Key == key {
					return attr.Value, true
				}
			}
		}
	}
	return slog.Value{}, false
}

func StringTag(key string) func(value string) slog.Attr {
	return func(value string) slog.Attr {
		return slog.String(key, value)
	}
}

func IntTag(key string) func(value int) slog.Attr {
	return func(value int) slog.Attr {
		return slog.Int(key, value)
	}
}

func AnyTag(key string) func(value any) slog.Attr {
	return func(value any) slog.Attr {
		return slog.Any(key, value)
	}
}

func DebugString(err error) string {
	var b strings.Builder

	b.WriteString(err.Error())
	b.WriteByte('\n')
	b.WriteByte('\n')
	for rerr := range All(err) {
		b.WriteString("=>")
		b.WriteString(rerr.Msg)
		b.WriteByte('\n')
		for _, arg := range rerr.Args {
			if attr, ok := arg.(slog.Attr); ok {
				b.WriteString("===>")
				b.WriteString(attr.Key)
				b.WriteByte('=')
				b.WriteString(attr.Value.String())
				b.WriteByte('\n')
			} else {
				b.WriteString("===>")
				b.WriteString(fmt.Sprint(arg))
				b.WriteByte('\n')
			}
		}
	}

	return b.String()
}

func SlogDebugValue(err error) slog.Value {
	var debug []slog.Attr
	for rerr := range All(err) {
		args := make([]slog.Attr, 0, len(rerr.Args))
		for i, arg := range rerr.Args {
			if attr, ok := arg.(slog.Attr); ok {
				args = append(args, attr)
			} else {
				args = append(args, slog.Any(strconv.Itoa(i), arg))
			}
		}
		debug = append(debug, slog.Attr{rerr.Msg, slog.GroupValue(args...)})
	}

	return slog.GroupValue(debug...)
}
