package main

func main() {
	server := NewGRPCServer(":9000")
	if err := server.Run(); err != nil {
		panic(err)
	}
}
