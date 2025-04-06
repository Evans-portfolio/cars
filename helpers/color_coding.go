package helpers

/*
Here is color and text formatting codes for the console output. And some examples how to use them.

// Text formatting
fmt.Println(Bold + Red + "Bold Red Text" + Reset)
fmt.Println(Underline + Green + "Underlined Green Text" + Reset)

// Bright colors
fmt.Println(BrightYellow + "Bright Yellow Text" + Reset)
fmt.Println(BgBrightBlue + White + "Bright Blue Background with White Text" + Reset)

// Cursor movement
fmt.Printf("This will stay here.%s", fmt.Sprintf(CursorUp, 1))
fmt.Println("This text moves the cursor up by 1 line.")
*/

const (
	// Reset
	Reset = "\033[0m"

	// Text Formatting
	Bold          = "\033[1m"
	Dim           = "\033[2m"
	Italic        = "\033[3m" // Not widely supported
	Underline     = "\033[4m"
	Blink         = "\033[5m"
	Inverted      = "\033[7m"
	Hidden        = "\033[8m"
	Strikethrough = "\033[9m"

	// Foreground Colors
	Black   = "\033[30m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"
	Default = "\033[39m"

	// Bright Foreground Colors
	BrightBlack   = "\033[90m"
	BrightRed     = "\033[91m"
	BrightGreen   = "\033[92m"
	BrightYellow  = "\033[93m"
	BrightBlue    = "\033[94m"
	BrightMagenta = "\033[95m"
	BrightCyan    = "\033[96m"
	BrightWhite   = "\033[97m"

	// Background Colors
	BgBlack   = "\033[40m"
	BgRed     = "\033[41m"
	BgGreen   = "\033[42m"
	BgYellow  = "\033[43m"
	BgBlue    = "\033[44m"
	BgMagenta = "\033[45m"
	BgCyan    = "\033[46m"
	BgWhite   = "\033[47m"
	BgDefault = "\033[49m"

	// Bright Background Colors
	BgBrightBlack   = "\033[100m"
	BgBrightRed     = "\033[101m"
	BgBrightGreen   = "\033[102m"
	BgBrightYellow  = "\033[103m"
	BgBrightBlue    = "\033[104m"
	BgBrightMagenta = "\033[105m"
	BgBrightCyan    = "\033[106m"
	BgBrightWhite   = "\033[107m"

	// Cursor and Screen
	ClearScreen  = "\033[2J"
	ClearLine    = "\033[K"
	CursorUp     = "\033[%dA" // Use fmt.Sprintf(CursorUp, n)
	CursorDown   = "\033[%dB" // Use fmt.Sprintf(CursorDown, n)
	CursorRight  = "\033[%dC" // Use fmt.Sprintf(CursorRight, n)
	CursorLeft   = "\033[%dD" // Use fmt.Sprintf(CursorLeft, n)
	CursorToHome = "\033[H"
	CursorToPos  = "\033[%d;%dH" // Use fmt.Sprintf(CursorToPos, row, col)
)
