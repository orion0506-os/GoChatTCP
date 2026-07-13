package main

import ("fmt"
		"net"
)

func main(){
	
		var name string
		conn,err:=net.Dial("tcp","127.0.0.1:8000")
		if err!=nil{
			fmt.Print("error occured",err)
		}
		fmt.Println("conected enter name:")
		fmt.Scan(&name)
		_,err=conn.Write([]byte(name))
		if err!=nil{
				fmt.Print("error occured",err)
		}
		fmt.Println("start chatting",name)
		for{
			var mess string
			fmt.Scan(&mess)
			_,err=conn.Write([]byte(mess))
			if err!=nil{
				fmt.Print("error occured",err)
		}
			n,error:=conn.Read([]byte(mess))
			if error!=nil{
				fmt.Print("error occured",error)
			}
			fmt.Print(name,":",mess[:n])
	}
}