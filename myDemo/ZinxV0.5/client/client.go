package main

import (
	"fmt"
	"io"
	"net"
	"time"
	"zinx/znet"
)

/*
	模拟客户端
*/

func main() {

	fmt.Println("client start...")

	time.Sleep(1 * time.Second)

	// 1. 直接连接远程服务器，得到一个 conn 连接

	conn, err := net.Dial("tcp", "127.0.0.1:8999")
	if err != nil {
		fmt.Println("client start err, exit!")
		return
	}

	for {
		// 发送封包的 message 消息 MsgID: 0
		dp := znet.NewDataPack()
		binaryMsg, err := dp.Pack(znet.NewMsgPackage(0, []byte("Zinx V0.5 client Test Message")))
		if err != nil {
			fmt.Println("Pack error: ", err)
			break
		}
		if _, err := conn.Write(binaryMsg); err != nil {
			fmt.Println("Write error: ", err)
			break
		}

		// 服务器应该给我们回复一个 message 数据， MsgID: 1 pingpingping
		// 先读取流中的 head 部分，得到 ID 和 dataLen
		// 创建一个缓冲区
		binaryHead := make([]byte, dp.GetHeadLen())
		if _, err := io.ReadFull(conn, binaryHead); err != nil {
			fmt.Println("binaryHead Read err: ", err)
			break
		}

		// 再根据 DataLen 进行第二次读取，将 data 读出来
		// unpack 二进制的 binaryHead 到 msg 结构体中，得到 dataLen ，判断是否有数据
		msgHead, err := dp.Unpack(binaryHead)
		if err != nil {
			fmt.Println("client Unpack binaryHead err: ", err)
			break
		}
		if msgHead.GetMsgLen() > 0 {
			// 根据 DataLen 读第二次
			binaryData := make([]byte, msgHead.GetMsgLen())
			if _, err := io.ReadFull(conn, binaryData); err != nil {
				fmt.Println("client binaryData Read err: ", err)
				break
			}
			// 写出得到的数据
			fmt.Println("---> Recv Server Msg : ID = ", msgHead.GetMsgId(), ", len = ", msgHead.GetMsgLen(), " , data = ", string(binaryData))

		}

		// cpu 阻塞
		time.Sleep(1 * time.Second)
	}
}
