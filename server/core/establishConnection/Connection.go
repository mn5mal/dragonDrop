package Connection



import "net"
import "log"


func ConnectWithPerson(IP string, PORT string)(connection net.Conn, err error) {

        LocalAddres := IP + ":" + PORT // 192.168.1.11:443

        listener, err :=net.Listen("tcp" , LocalAddres)
        if err!=nil{
        
                log.Fatal(err)
        
                return connection, err
        }       



connection, err = listener.Accept()

        if err!=nil{
      
                return connection, err
       
          } else {
         
                return
        }

}

