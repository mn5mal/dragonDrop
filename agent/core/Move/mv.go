package Move

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	
	
)



func NavigateFS(connection net.Conn)(err error){
	// send the present loc to the server

	pwd, err := os.Getwd()
	if err != nil {
	fmt.Println("[-] Cant get present directory")
	}
	fmt.Println(pwd)

	pwd_raw := pwd + "\n"
	nbyte, err := connection.Write([]byte(pwd_raw))
	// can with out down line
	if err != nil{
	fmt.Print("[-] ", nbyte, " wasnt written")
	}

	fmt.Println("[+] ", nbyte, " was written")



	CommandReader := bufio.NewReader(connection)

	loopControl := true


	for loopControl {


		user_command_raw, err := CommandReader.ReadString('\n')
		if err != nil{
		fmt.Println("[-] Unable to read command")
		}
		user_command := strings.TrimSuffix(user_command_raw, "\n")
	
		if user_command_raw == "stop\n"{   
			CommandReader.Reset(connection)
		loopControl = false
			break
			 //added
		}else{
	
	
	
		// cd ..
		//[cd ..]
		//cd 
		user_command_arr := strings.Split(user_command, " ")


		if len(user_command_arr) > 1 {
		dir2move := user_command_arr[1]
		err = os.Chdir(dir2move)
		if err != nil {
		fmt.Println("[-] unable to change dir")
		}
		}

		pwd, err = os.Getwd()
		// can with out down line
		if err != nil{
		fmt.Println("[-] cant get the dir")
		}



		nbytes, err := connection.Write([]byte(pwd+"\n"))
		//can without down line
		if err != nil{
		fmt.Print("[-] Pwd was not written to the serv")
		}
		fmt.Println("[+] Pwd written to the serv", nbytes)
		}
	 
	}

	return
}