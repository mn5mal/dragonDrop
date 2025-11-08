package Download

import (
	"encoding/gob"
	"fmt"
	"net"
	"os"
)

type FileStruct struct{
FileName string
FileSize int
FileContent []byte

}

func CheckExistance (fileName string)(bool){

	if _, err := os.Stat(fileName); err != nil {
		if os.IsNotExist(err){
			return false
		}
	}
return true
}

func ReadFileCountent(connection net.Conn)(err error){

	decoder := gob.NewDecoder(connection)

	fs := &FileStruct{}

	err = decoder.Decode(fs)

	file, err := os.Create(fs.FileName)

	if err != nil{
		fmt.Print("[-] unable to create the file")
	}
	defer file.Close()

	nbytes, err := file.Write(fs.FileContent)

		if err != nil {
			fmt.Println("[-] unable to write file")
		}else {
			fmt.Println("[+]Number of bytes written: ", nbytes)
		}

		var status string 

		if CheckExistance(fs.FileName){
			status = "[+] sucessfully written"
		}else {
			status = "[-] undable to write file"
		}

		connection.Write([]byte(status+ "\n"))

return	
}