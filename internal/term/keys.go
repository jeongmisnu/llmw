package term

import "bufio"

// Key is one key press read in raw mode.
type Key int

const (
	KeyOther Key = iota
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyEnter
	KeySpace
	KeyEsc
	KeyQuit // q or Ctrl-C or Ctrl-D
	KeyHome
	KeyEnd
)

// ReadKey reads one key. Digits come back as KeyOther with the rune.
func ReadKey(r *bufio.Reader) (Key, rune, error) {
	b, err := r.ReadByte()
	if err != nil {
		return KeyQuit, 0, err
	}
	switch b {
	case '\r', '\n':
		return KeyEnter, 0, nil
	case ' ':
		return KeySpace, ' ', nil
	case 3, 4, 'q', 'Q':
		return KeyQuit, rune(b), nil
	case 'k':
		return KeyUp, 'k', nil
	case 'j':
		return KeyDown, 'j', nil
	case 0x1b:
		if r.Buffered() == 0 {
			return KeyEsc, 0, nil
		}
		b2, _ := r.ReadByte()
		if b2 != '[' && b2 != 'O' {
			return KeyEsc, 0, nil
		}
		b3, _ := r.ReadByte()
		switch b3 {
		case 'A':
			return KeyUp, 0, nil
		case 'B':
			return KeyDown, 0, nil
		case 'C':
			return KeyRight, 0, nil
		case 'D':
			return KeyLeft, 0, nil
		case 'H':
			return KeyHome, 0, nil
		case 'F':
			return KeyEnd, 0, nil
		}
		for b3 >= '0' && b3 <= '9' || b3 == ';' { // ESC [ 1 ~ and friends
			b3, _ = r.ReadByte()
		}
		return KeyOther, 0, nil
	}
	r.UnreadByte()
	ru, _, err := r.ReadRune()
	return KeyOther, ru, err
}
