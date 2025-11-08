package Move


import "bufio"
import "strings"
import "net"
import "fmt"
import "os"

func NavigateFS(connection net.Conn)(err error){
 ConnectionReader := bufio.NewReader(connection)
 initial_pwd_raw, err := ConnectionReader.ReadString('\n')
initial_pwd := strings.TrimSuffix(initial_pwd_raw, "\n")

loopControl := true

for loopControl{

fmt.Print(initial_pwd, " >> ")
//C:\Windows\etc

CommandReader := bufio.NewReader(os.Stdin)
user_command_raw, err := CommandReader.ReadString('\n')
if err != nil{
fmt.Println("[-] Unable to read command")
}
nbyte, err := connection.Write([]byte(user_command_raw))
fmt.Println("[+] ", nbyte, " were sent to the vmachine")

	if user_command_raw == "stop\n"{
	loopControl = false
CommandReader.Reset(connection) //added 
break
	
	}



new_pwd, err := ConnectionReader.ReadString('\n')
fmt.Println("[+] Working dir changed to", new_pwd)
initial_pwd = new_pwd


	}
return
}

