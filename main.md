package main

import (
	"errors"
	"fmt"
	"net/http"
	"time"
)

func main() {
	fmt.Println("สวัสดี, นี่คือโปรแกรมแรกของฉัน!")
	// loops(1, 10)
	// array()
	// mapData()
	// userInfo()
	// Pointers()
	// somchai := UserMethod{Name: "สมชาย", Age: 25}

	// // เรียกใช้ Method ผ่านตัวแปรได้เลย คล้ายๆ กับ OOP ในภาษาอื่น
	// somchai.SayHello()
	// result, err := divide(10, 1)

	// // เราจะเช็กเสมอว่า err มีค่าไหม (ถ้าไม่เท่ากับ nil แปลว่ามี error เกิดขึ้น)
	// if err != nil {
	// 	fmt.Println("เกิดข้อผิดพลาด:", err)
	// 	return // หยุดการทำงาน
	// }

	// fmt.Println("ผลลัพธ์คือ:", result)
	// go task("A (เบื้องหลัง)")

	// // อันนี้ทำงานปกติในบรรทัดหลัก
	// task("B (หลัก)")

	// fmt.Println("ทำงานเสร็จสิ้นทั้งหมด!")

	// myChannel := make(chan string)

	// // สั่งให้ฟังก์ชันแยกไปทำงานเบื้องหลัง พร้อมโยนท่อให้ไปด้วย
	// go sendData(myChannel)

	// // ใช้เครื่องหมาย <- เพื่อ "รับ" ข้อมูลจากท่อ (โปรแกรมจะรอจนกว่าจะมีข้อมูลส่งมา)
	// message := <-myChannel

	// fmt.Println("ได้รับข้อความ:", message)

	// dog := Dog{}
	// cat := Cat{}

	// makeSound(dog) // พิมพ์ "โฮ่ง!"
	// makeSound(cat) // พิมพ์ "เหมียว!"

	// defer fmt.Println("3. ปิดการเชื่อมต่อฐานข้อมูล")

	// fmt.Println("1. เปิดการเชื่อมต่อฐานข้อมูล")
	// fmt.Println("2. กำลังดึงข้อมูลผู้ใช้งาน...")

	http.HandleFunc("/", homePage)

	fmt.Println("เซิร์ฟเวอร์กำลังรันอยู่ที่ http://localhost:8080")

	// สั่งรันเซิร์ฟเวอร์ที่พอร์ต 8080
	http.ListenAndServe(":8080", nil)
}

func loops(a int, b int) {
	for i := a; i <= b; i++ {
		fmt.Println("รอบที่", i)
	}

	count := 1
	for count <= 3 {
		fmt.Println("รอบที่", count)
		count++
	}
}

func array() {
	// การสร้าง Slice ของข้อความ (string)
	fruits := []string{"Apple", "Banana"}

	// การเพิ่มข้อมูลเข้าไปใน Slice ใช้คำสั่ง append
	fruits = append(fruits, "Orange")

	fmt.Println(fruits) // ผลลัพธ์: [Apple Banana Orange]

	// การดึงข้อมูลมาใช้ (เริ่มนับตำแหน่งที่ 0)
	fmt.Println("ผลไม้ชิ้นแรกคือ:", fruits[0])
}

func mapData() {
	// สร้าง map ที่มีคีย์เป็น string และค่าเป็น int
	scores := map[string]int{
		"Math":    80,
		"Science": 90,
		"English": 100,
	}

	// การเพิ่มหรือแก้ไขข้อมูล
	scores["Computer"] = 95

	// การเรียกดูข้อมูล
	fmt.Println("คะแนน Computer คือ:", scores)
}

// โครงสร้าง structs

type User struct {
	Name  string
	Age   int
	Email string
}

func userInfo() {
	// การสร้าง Struct
	user1 := User{
		Name:  "John",
		Age:   30,
		Email: "john@example.com",
	}

	fmt.Println("ชื่อผู้ใช้:", user1.Name)
	fmt.Println("อีเมล:", user1.Email)
}

func Pointers() {
	age := 25

	// สร้างตัวแปร pointer ชี้ไปที่ตำแหน่งหน่วยความจำของ age
	agePointer := &age

	fmt.Println("ค่าของ age:", age)
	fmt.Println("ตำแหน่งหน่วยความจำ:", agePointer)

	// เปลี่ยนแปลงค่า age ผ่าน pointer
	*agePointer = 30

	fmt.Println("ค่าของ age ถูกเปลี่ยนเป็น:", age)
}

// การใช้งาน methods

type UserMethod struct {
	Name string
	Age  int
}

func (u UserMethod) SayHello() {
	fmt.Println("สวัสดี! ฉันชื่อ", u.Name, "อายุ", u.Age, "ปี")
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("หารด้วยศูนย์ไม่ได้นะ!") // สร้าง error ขึ้นมา
	}
	return a / b, nil // nil แปลว่า "ว่างเปล่า/ไม่มีอะไร" (ไม่มี error)
}

func task(name string) {
	for i := 1; i <= 3; i++ {
		fmt.Println(name, "กำลังทำรอบที่", i)
		time.Sleep(1 * time.Second) // จำลองการใช้เวลาทำงาน 1 วินาที
	}
}

func sendData(ch chan string) {
	// ใช้เครื่องหมาย <- เพื่อ "ส่ง" ข้อมูลเข้าไปในท่อ
	ch <- "นี่คือข้อมูลจาก Goroutine เบื้องหลัง!"
}

type Speaker interface {
	Speak() string
}

type Dog struct{}

func (d Dog) Speak() string { return "โฮ่ง!" }

type Cat struct{}

func (c Cat) Speak() string { return "เหมียว!" }
func makeSound(s Speaker) {
	fmt.Println(s.Speak())
}

func homePage(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "ยินดีต้อนรับสู่เว็บเซิร์ฟเวอร์ภาษา Go ของฉัน!")
}
