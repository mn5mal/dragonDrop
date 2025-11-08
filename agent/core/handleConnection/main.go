package handleConnection

import "net"

func ConWithServer(ServerIP string, Port string )(connection net.Conn, err error){
	
	ServerAddres := ServerIP + ":" + Port

	connection, err = net.Dial("tcp", ServerAddres)
	
	if err != nil {
		
		return

	} 
 	
	return

}