package greeting

var DefaultName = "world"

func Hello(name string) string {
	return "Hello, " + name + "!"
}
