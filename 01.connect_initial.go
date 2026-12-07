package gordp

import (
	"github.com/kdsmith18542/gordp/core"
	"github.com/kdsmith18542/gordp/glog"
	"github.com/kdsmith18542/gordp/proto/nla"
	"github.com/kdsmith18542/gordp/proto/pdu/connPdu"
)

func (c *Client) switchNLA() {
	// 发送 NegotiateMessage
	negotiate := nla.NewNegotiateMessage()
	negotiate.Write(c.stream)
	glog.Debugf("send negotiate message ok.")

	// 读取 ChallengeMessage
	challenge := &nla.ChallengeMessage{}
	challenge.Read(c.stream)
	glog.Debugf("recv challenge message ok")

	// Get channel binding token from TLS connection
	var channelBindingToken []byte
	if c.selectProtocol == connPdu.PROTOCOL_HYBRID || c.selectProtocol == connPdu.PROTOCOL_SSL {
		channelBindingToken = c.stream.ChannelBindingToken()
		glog.Debugf("channel binding token: %x", channelBindingToken)
	}

	// 发送 AuthenticateMessage
	pk := c.stream.PubKey()
	auth := nla.NewAuthenticateMessage(c.option.UserName, c.option.Password)
	auth.CalcChallenge(negotiate, challenge, channelBindingToken).Sign(pk).Write(c.stream)

	// 读取 PubKeyAuth
	tsReq := &nla.TSRequest{}
	tsReq.Read(c.stream)
	glog.Debugf("PubKeyAuth: %v bytes", len(tsReq.PubKeyAuth))

	// 发送 Credentials
	tpCred := nla.TSPasswordCreds{
		DomainName: []byte(""),
		UserName:   []byte(c.option.UserName),
		Password:   []byte(c.option.Password),
	}
	if challenge.Must.NegotiateFlags&nla.NTLMSSP_NEGOTIATE_UNICODE != 0 {
		tpCred.UserName = core.UnicodeEncode(c.option.UserName)
		tpCred.Password = core.UnicodeEncode(c.option.Password)
	}
	tCred := nla.TSCredentials{CredType: 1, Credentials: tpCred.Serialize()}
	authInfo := auth.Optional.NtlmSec.Serialize(tCred.Serialize())
	nla.NewTsRequest().SetAuthInfo(authInfo).Write(c.stream)
}

// Connection Sequence
// https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-rdpbcgr/023f1e69-cfe8-4ee6-9ee0-7e759fb4e4ee
func (c *Client) negotiation() {
	reqPdu := connPdu.NewClientConnectionRequestPDU()
	reqPdu.Write(c.stream)

	resPdu := &connPdu.ServerConnectionConfirmPDU{}
	resPdu.Read(c.stream)

	switch resPdu.ProtocolNeg.Result {
	case connPdu.PROTOCOL_RDP:
		// Standard RDP Security (RC4 security exchange, 04.security_commencement.go)
		// is not implemented. Continuing would send the Client Info PDU —
		// including the password — over plain TCP, so fail closed.
		core.Throw("Standard RDP Security (PROTOCOL_RDP) is not implemented; refusing to send credentials unencrypted (server must support PROTOCOL_SSL or PROTOCOL_HYBRID)")
	case connPdu.PROTOCOL_SSL:
		c.stream.SwitchSSL()
	case connPdu.PROTOCOL_HYBRID:
		c.stream.SwitchSSL()
		c.switchNLA()
	default:
		core.Throw("invalid protocol")
	}

	c.selectProtocol = resPdu.ProtocolNeg.Result
}
