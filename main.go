package main

import "fmt"

// 演示 Go 语言的嵌入类型（Type Embedding）

// 基类（被嵌入的类型）
type Reader struct{}

func (r Reader) Read(p []byte) (n int, err error) {
	fmt.Println("Reader.Read 被调用")
	return len(p), nil
}

func (r Reader) ReadByte() byte {
	fmt.Println("Reader.ReadByte 被调用")
	return 'A'
}

// 另一个基类
type Writer struct{}

func (w Writer) Write(p []byte) (n int, err error) {
	fmt.Println("Writer.Write 被调用")
	return len(p), nil
}

// 嵌入单个类型
type ReadCloser struct {
	Reader // 嵌入 Reader
}

// 重写嵌入的方法
func (rc ReadCloser) Read(p []byte) (n int, err error) {
	fmt.Println("ReadCloser.Read 重写版本被调用")
	return rc.Reader.Read(p) // 调用嵌入的 Reader
}

// 嵌入多个类型
type ReadWriter struct {
	Reader
	Writer
}

// 接口嵌入
type ReadWriterInterface interface {
	ReaderInterface
	WriterInterface
}

type ReaderInterface interface {
	Read(p []byte) (n int, err error)
}

type WriterInterface interface {
	Write(p []byte) (n int, err error)
}

// 具体类型实现接口
type File struct {
	Reader
	Writer
}

func (f File) Read(p []byte) (n int, err error) {
	fmt.Println("File.Read 实现")
	return len(p), nil
}

func (f File) Write(p []byte) (n int, err error) {
	fmt.Println("File.Write 实现")
	return len(p), nil
}

// 嵌入结构体
type Person struct {
	Name string
	Age  int
}

func (p Person) SayHello() {
	fmt.Printf("你好，我叫 %s\n", p.Name)
}

type Employee struct {
	Person         // 嵌入结构体
	Company string // 自己的字段
	ID     string
}

// 重写方法
func (e Employee) SayHello() {
	fmt.Printf("你好，我是 %s，来自 %s\n", e.Name, e.Company)
}

func main() {
	// ========== 嵌入类型的基本用法 ==========
	fmt.Println("=== 嵌入类型 ===")

	rc := ReadCloser{}
	rc.Read([]byte("test")) // 调用重写的版本
	rc.Reader.Read([]byte("test")) // 直接调用嵌入的类型

	// ========== 嵌入多个类型 ==========
	fmt.Println("\n=== 嵌入多个类型 ===")

	rw := ReadWriter{}
	rw.Read([]byte("test")) // 嵌入的 Reader
	rw.Writer.Write([]byte("test")) // 嵌入的 Writer

	// ========== 接口嵌入 ==========
	fmt.Println("\n=== 接口嵌入 ===")

	var f File
	var rw2 ReadWriterInterface = f
	rw2.Read([]byte("test"))
	rw2.Write([]byte("test"))

	// ========== 结构体嵌入 ==========
	fmt.Println("\n=== 结构体嵌入 ===")

	emp := Employee{
		Person: Person{Name: "张三", Age: 30},
		Company: "Google",
		ID: "12345",
	}

	// 访问嵌入的字段
	fmt.Printf("姓名: %s, 年龄: %d\n", emp.Name, emp.Age)
	fmt.Printf("公司: %s, ID: %s\n", emp.Company, emp.ID)

	// 调用方法（优先调用自己的，然后是嵌入的）
	emp.SayHello() // 调用重写的版本
	emp.Person.SayHello() // 直接调用嵌入的

	// ========== 初始化 ==========
	fmt.Println("\n=== 初始化 ===")

	// 使用嵌入类型的默认值
	type DefaultConfig struct {
		Server struct {
			Port int
		}
	}

	// 嵌入nil指针是安全的
	dc := DefaultConfig{}
	fmt.Printf("默认端口: %d\n", dc.Server.Port)
}
