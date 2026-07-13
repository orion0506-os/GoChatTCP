package main 

import ("net"
		"fmt"
)

func main(){
	listener,err:=net.Listen("tcp",":8000")
	if err!=nil{
		fmt.Println("error Occured",err)
		return 
	}
	defer listener.Close()
	fmt.Println("server started at 8000 port")
	for{
	conn,err:=listener.Accept()
	if err!=nil{
		fmt.Println("error Occured",err)
		continue
	}
	fmt.Println("client connected",conn)
	go handleRequest(conn)
	}
}
func handleRequest(conn net.Conn){
	defer conn.Close()
	buffer:=make([]byte,1024)
	n, err := conn.Read(buffer)
	if err!=nil{
			fmt.Println("error Occured",err)
			return
		}
	username := string(buffer[:n])
	fmt.Println(username,"connected")
	for{
		n,err:=conn.Read(buffer)
		if err!=nil{
			fmt.Println("error Occured",err)
			return
		}
		
		fmt.Println(username,":",string(buffer[:n]))
	
		_,error:=conn.Write(buffer[:n])
		if error!=nil{
			fmt.Println("error Occured",error)
			return
		}
	}

}