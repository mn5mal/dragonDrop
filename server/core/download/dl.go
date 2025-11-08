package download

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

type FileList struct{
	Files []string
}

type Data struct{
	FileName string
	FileSize int
	FileContent []byte
}





func DownloadFCli (connection net.Conn)(err error){

	filesStruct := &FileList{}

	decoder := gob.NewDecoder(connection)

	err = decoder.Decode(filesStruct)

	for index, fileName := range filesStruct.Files{
	fmt.Println("\t", index, "\t", fileName)
	}

	fmt.Print("[+] select file: ")
	reader := bufio.NewReader(os.Stdin)

	file2DownloadIndex_raw, err := reader.ReadString('\n')
	file2DownloadIndex := strings.TrimSuffix(file2DownloadIndex_raw, "\n")
	
	file_index, _ := strconv.Atoi(file2DownloadIndex)
	
	FileName := filesStruct.Files[file_index]

	nbyte, err := connection.Write([]byte(FileName+ "\n"))
	fmt.Println("[+] File name sent: ", nbyte)
	
	decod := gob.NewDecoder(connection)
	fs := &Data{}

	err = decod.Decode(fs)
	file, err := os.Create(fs.FileName)
	
	nbytes, err := file.Write(fs.FileContent)
	fmt.Println("[+] File downloaded successfully, ", nbytes)

return
}


func DlFoldersFromServer (connection net.Conn)(err error){

	filesStruct := &FileList{}

	decoder := gob.NewDecoder(connection)

	err = decoder.Decode(filesStruct)

	for index, folderName := range filesStruct.Files{
	fmt.Println("\t", index, "\t", folderName)
	}

	fmt.Print("[+] select folder: ")
	reader := bufio.NewReader(os.Stdin)

	folder2DownloadIndex_raw, err := reader.ReadString('\n')
	folder2DownloadIndex := strings.TrimSuffix(folder2DownloadIndex_raw, "\n")
	
	folder_index, _ := strconv.Atoi(folder2DownloadIndex)
	
	FolderName := filesStruct.Files[folder_index]

	nbyte, err := connection.Write([]byte(FolderName+ "\n"))
	fmt.Println("[+] Folder name sent: ", nbyte)

return
}
