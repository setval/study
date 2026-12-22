package main

import "fmt"

type MyErr struct {
	Msg string
}

func (e *MyErr) Error() string {
	return e.Msg
}

type Printer interface {
	Print()
}

type Doc struct {
	Title string
}

func (d Doc) Print() {
	fmt.Println("doc:", d.Title)
}

type MutableDoc struct {
	Title string
}

func (d *MutableDoc) Print() {
	fmt.Println("mutable doc:", d.Title)
}

func getErr(fail bool) error {
	var err *MyErr
	if fail {
		err = &MyErr{Msg: "boom"}
	}
	return err
}

func main() {
	var p *MyErr
	var e error = p
	var a any = p
	var eNil error

	fmt.Println("p == nil:", p == nil)
	fmt.Println("e == nil:", e == nil)
	fmt.Println("a == nil:", a == nil)
	fmt.Println("e == eNil:", e == eNil)
	fmt.Println("e == a:", e == a)
	fmt.Println("getErr(false) == nil:", getErr(false) == nil)

	var d Doc = Doc{Title: "spec"}
	var pr1 Printer = d
	var pr2 Printer = &d
	pr1.Print()
	pr2.Print()

	var md MutableDoc = MutableDoc{Title: "draft"}
	var pr3 Printer = &md
	pr3.Print()

	// var pr4 Printer = md
	// pr4.Print()
}
