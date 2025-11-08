package ExecuteSysCommandsWin

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"strings"
)

type Command struct{
	CmdOutput string
	CmdError string
}

func ExecuteCommandWindows(connection net.Conn)(err error){

	reader := bufio.NewReader(connection)
	
	commandloop := true

	for commandloop{

		raw_user_input, err := reader.ReadString('\n')

		if err != nil {
			fmt.Print(err)
			continue
		}
		
		user_input := strings.TrimSuffix(raw_user_input, "\n")
		
		
		if user_input == "stop"{
		commandloop = false
		reader.Reset(connection)
		break
		}else{
			
			
		
			fmt.Println("[+] User Command ", user_input)

			//if runtime.GOOS == "windows"{
				//execute here win
			//	exec.Command("powershell.exe", "/C", user_input)
			//}else{
				
				// linux execute here
			//}
				
			var cmd_instance *exec.Cmd

			if runtime.GOOS == "windows"{
				cmd_instance = exec.Command("powershell.exe", "/C", user_input)
			}else {
				cmd_instance = exec.Command(user_input)
			}

			var output bytes.Buffer
			var commandErr bytes.Buffer

			cmd_instance.Stdout = &output
			cmd_instance.Stderr = &commandErr

			err = cmd_instance.Run()
			if err != nil{
				fmt.Println(err)
			}

			cmdStruct := &Command{}

			cmdStruct.CmdOutput = output.String()
			cmdStruct.CmdError = commandErr.String()

			encoder := gob.NewEncoder(connection)

			err = encoder.Encode(cmdStruct)

			if err != nil{
				fmt.Println(err)
				continue
			}

		}

	}



	return
}