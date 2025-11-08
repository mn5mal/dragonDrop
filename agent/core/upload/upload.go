package upload

import (
	"archive/zip"
	"bufio"
	"encoding/gob"
	"fmt"
	"io/ioutil"
	"net"
	"os"
	"strings"
	"log"
)

type filelist struct{
Files []string
}

type Data struct {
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





func Up2theServ(connection net.Conn) error {
    var files []string
    filesArr, err := ioutil.ReadDir(".")
    if err != nil {
        log.Println("error reading dir", err)
        return err
    }

    for _, file := range filesArr {
        mode := file.Mode()
        if mode.IsRegular() {
            files = append(files, file.Name())
        }
    }

    log.Println("files:", filesArr)

    file_list := &filelist{Files: files}
    enc := gob.NewEncoder(connection)
    err = enc.Encode(file_list)
    if err != nil {
        log.Println("error encoding:", err)
        return err
    }

    reader := bufio.NewReader(connection)
    fileName2Download_raw, err := reader.ReadString('\n')
    if err != nil {
        log.Println("error reading connection:", err)
        return err
    }

    fileName2Download := strings.TrimSuffix(fileName2Download_raw, "\n")

    contents, err := readFileCountent(fileName2Download)
    if err != nil {
        log.Println("error reading file:", err)
        return err
    }

    fs := &Data{
        FileName:    fileName2Download,
        FileSize:    len(contents),
        FileContent: contents,
    }

    encoder := gob.NewEncoder(connection)

    err = encoder.Encode(fs)
    if err != nil {
        log.Println("error encoding fs:", err)
        return err
    }

    return nil
}



func addFilesToZip(ZipWriter *zip.Writer, basePath string, baseInZip string){

	files, err :=ioutil.ReadDir(basePath)
	if err!= nil{
	fmt.Println()
	}
	for _, file := range files{
	fmt.Println("[+]", basePath+file.Name())

	if !file.IsDir(){
		data, err := ioutil.ReadFile(basePath +"/"+ file.Name())   ////// "/"
		if err != nil{
			fmt.Println(err)
		}
	
		f, err := ZipWriter.Create(baseInZip + file.Name())
		if err != nil{
			fmt.Println(err)
		}
		_, err = f.Write(data)
		if err != nil{               //added
			fmt.Println(err)  
		}
		}else if file.IsDir(){
		newBase := baseInZip + "/" + file.Name() + "/"
		fmt.Println("Adding subdir: ", file.Name())
		fmt.Println("Adding subdir: ", newBase)

		addFilesToZip(ZipWriter, newBase, baseInZip+file.Name()+ "/")
		}

	}
}





func ZipWriter (baseFolder, outputFileName string){
outputFile, err := os.Create(outputFileName)
if err !=nil{
	fmt.Println(err)
}
defer outputFile.Close()


ZipWriter := zip.NewWriter(outputFile)
addFilesToZip(ZipWriter, baseFolder, "")


err = ZipWriter.Close()
if err !=nil{
	fmt.Println(err)
}

}


/* func UpFolder2Serv (connection net.Conn)(err error){

	rootDir := "."
	var folders []string

	elements, _ := ioutil.ReadDir(rootDir)

	for index, file := range elements {

		if file.IsDir(){
			fmt.Println(index, " ", file.Name())
			folders = append(folders, file.Name())

		}
	}

	file_list :=&filelist{Files:folders}
	enc := gob.NewEncoder(connection)
	err = enc.Encode(file_list)	

	reader := bufio.NewReader(connection)
	folderName2Dl_raw, err := reader.ReadString('\n')
	
	folderName2Dl := strings.TrimSuffix(folderName2Dl_raw, "\n")
	ZipWriter(folderName2Dl, folderName2Dl + ".zip")

	return
} */



func UpFolder2Serv (connection net.Conn)(err error){

	rootDir := "."
	var folders []string

	elements, _ := ioutil.ReadDir(rootDir)
	if err != nil {
		return err
	}


	for _, file := range elements {
		if file.IsDir() {
			fmt.Println(file.Name())
			folders = append(folders, file.Name())
		}
	}


	file_list :=&filelist{Files:folders}
	enc := gob.NewEncoder(connection)
	err = enc.Encode(file_list)	
	if err != nil {
		return err
	}


	reader := bufio.NewReader(connection)
	folderName2Dl_raw, err := reader.ReadString('\n')
	if err != nil {
		return err
	}


	folderName2Dl := strings.TrimSuffix(folderName2Dl_raw, "\n")
	ZipWriter(folderName2Dl, folderName2Dl + ".zip")

	return
} 




	
		//return ZipFolder(rootDir+"/"+folderName2Dl, folderName2Dl+".zip")
