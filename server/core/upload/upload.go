package Upload

import (
	"bufio"
	"encoding/gob"
	"errors"
	"fmt"
	"net"
	"os"
)


type FileStruckt struct {
FileName string
FileSize int
FileContent []byte

}


func readFileCountent(fileName string) ([]byte, error) {

	file, err := os.Open(fileName)
	if err != nil {
		fmt.Println("[-] Unable to open the file")
		return nil, err
	}

	defer file.Close()

	stats, _ := file.Stat()  // error switch _
	FileSize := stats.Size()
	fmt.Println("[+] The file contains", FileSize, "bytes")

	bytes := make([]byte, FileSize)
	buffer := bufio.NewReader(file)
	_, err = buffer.Read(bytes)

	return bytes, err
}

func CheckExistance(fileName string) bool {
	if _, err := os.Stat(fileName); err != nil {
		if os.IsNotExist(err) {
			return false
		}
	}
	return true
}

func UploadF(connection net.Conn) (err error) {
	fileName := "file.jpeg"

	fileExistance := CheckExistance(fileName)
	fmt.Println(fileExistance)
	if !fileExistance {
		err = errors.New("file doesnt not found")
		return err
	}
	
	content, _ := readFileCountent(fileName) // err - _ 

	fileSize := len(content)

	
	fs := &FileStruckt{

		FileName: fileName,
	FileSize: fileSize,
	FileContent: content,

	}

	
	//err := gob.NewEncoder(connection)
			encoder := gob.NewEncoder(connection)
	err = encoder.Encode(fs)

	if err != nil{
	fmt.Println("[-] Error encoding")
	return
	}

reader := bufio.NewReader(connection)
status, err := reader.ReadString('\n')
	fmt.Println(status)



	return
}


