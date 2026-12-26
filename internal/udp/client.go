package udp

import "net"

// Client 对应 Java 的 UdpSimpleClient：发送数据到 127.0.0.1:3409。
type Client struct{}

func NewClient() *Client {
	return &Client{}
}

// SendMessage 发送原始字节帧到设备端口（127.0.0.1:3409）。
func (c *Client) SendMessage(message []byte) error {
	addr, err := net.ResolveUDPAddr("udp", "127.0.0.1:3409")
	if err != nil {
		return err
	}
	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Write(message)
	return err
}
