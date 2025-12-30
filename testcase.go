package gohttptest

type TestCase struct {
	Method              string
	Path                string
	Payload             any
	ExpectedCode        int
	ExpectedBody        any
	ExpectedBodyPattern string
}
