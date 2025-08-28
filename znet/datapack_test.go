package znet

import (
	"fmt"
	"io"
	"net"
	"testing"
)

/*
	使用前需要注释掉 utils/globalobj.go 中的 line 68
	`GlobalObject.Reload()`
*/

// 负责测试 datapack 拆包、封包的单元测试
func TestDataPack(t *testing.T) {

	/*
		模拟的服务器
	*/

	// 1.创建 socketTCP
	listener, err := net.Listen("tcp", "127.0.0.1:7777")
	if err != nil {
		fmt.Println("server listen err: ", err)
		return
	}

	// 创建一个 go 承载负责从客户端处理业务
	go func() {
		// 2.从客户端读取数据，拆包处理
		for {
			conn, err := listener.Accept()
			if err != nil {
				fmt.Println("accept error:", err)
				break
			}

			go func(conn net.Conn) {
				// 处理客户端的请求
				// -----> 拆包的过程 <-----
				// 创建 DataPack 实例
				dp := NewDataPack()
				for {
					// 1. 第一次从 conn 读，把包的 head 读出来
					headData := make([]byte, dp.GetHeadLen())
					_, err := io.ReadFull(conn, headData)
					if err != nil {
						fmt.Println("read head error: ", err)
						return
					}

					msgHead, err := dp.Unpack(headData)
					if err != nil {
						fmt.Println("server unpack err: ", err)
						return
					}
					if msgHead.GetMsgLen() > 0 {
						// msg 是有数据的，需要进行二次读取
						msg := msgHead.(*Message)
						msg.Data = make([]byte, msg.GetMsgLen())

						// 2. 第二次从 conn 读，根据 head 中的 datalen 再读取 data 内容
						// 根据 dataLen 的长度再次从 io 流中读取
						_, err := io.ReadFull(conn, msg.Data)
						if err != nil {
							fmt.Println("server unpack data err: ", err)
							return
						}
						// 完整的一个消息已经读取完毕
						fmt.Println("-----> Recv MsgID: ", msg.Id, ", dataLen = ", msg.DataLen, ", data = ", string(msg.Data))

					}
				}

			}(conn)
		}
	}()

	/*
		模拟客户端
	*/
	conn, err := net.Dial("tcp", "127.0.0.1:7777")
	if err != nil {
		fmt.Println("client dial err: ", err)
		return
	}
	// 创建一个封包对象 dp
	dp := NewDataPack()
	// 模拟粘包过程，封装两个 msg 同时发送
	// 封装 msg1 包
	msg1 := &Message{
		Id:      1,
		DataLen: 4,
		Data:    []byte{'z', 'i', 'n', 'x'},
	}
	sendData1, err := dp.Pack(msg1)
	if err != nil {
		fmt.Println("client pack msg1 err: ", err)
		return
	}
	// 封装 msg2 包
	msg2 := &Message{
		Id:      2,
		DataLen: 7,
		Data:    []byte{'h', 'e', 'l', 'l', 'o', '!', '!'},
	}
	sendData2, err := dp.Pack(msg2)
	if err != nil {
		fmt.Println("client pack msg2 err: ", err)
		return
	}
	// 两个包粘在一起
	sendData1 = append(sendData1, sendData2...)
	// 一次性发给客户端
	conn.Write(sendData1)

	// 客户端阻塞
	select {}
}
