# Go 嵌入类型 Demo

## 简介

演示 Go 语言中的类型嵌入（Type Embedding），实现组合代替继承。

## 基本原理

Go 没有继承，通过嵌入其他类型实现代码复用。

## 启动和使用

### 环境要求
- Go 1.21+

### 安装和运行

```bash
cd go-embedding-demo
go run main.go
```

## 教程

### 结构体嵌入

```go
type Person struct {
    Name string
    Age  int
}

type Employee struct {
    Person         // 嵌入
    Company string // 自己的字段
}
```

### 方法提升

```go
emp := Employee{}
emp.SayHello() // 调用 Person 的方法
emp.Person.SayHello() // 显式调用
```

### 重写方法

```go
func (e Employee) SayHello() {
    fmt.Printf("我是 %s，来自 %s\n", e.Name, e.Company)
}
```

### 接口嵌入

```go
type ReadWriter interface {
    Reader
    Writer
}
```

### 要点

1. 嵌入类型不是继承
2. 方法会被提升
3. 可以重写被嵌入的方法
4. 嵌入 nil 指针是安全的
