package mcs

import (
	"bytes"
	"github.com/kdsmith18542/gordp/glog"
	"github.com/kdsmith18542/gordp/proto/mcs/ber"
	"io"
)

type DomainParameters struct {
	MaxChannelIds   int
	MaxUserIds      int
	MaxTokenIds     int
	NumPriorities   int
	MinThoughput    int
	MaxHeight       int
	MaxMCSPDUsize   int
	ProtocolVersion int
}

func (p *DomainParameters) Write(w io.Writer) {
	ber.WriteInteger(w, p.MaxChannelIds)
	ber.WriteInteger(w, p.MaxUserIds)
	ber.WriteInteger(w, p.MaxTokenIds)
	ber.WriteInteger(w, p.NumPriorities)
	ber.WriteInteger(w, p.MinThoughput)
	ber.WriteInteger(w, p.MaxHeight)
	ber.WriteInteger(w, p.MaxMCSPDUsize)
	ber.WriteInteger(w, p.ProtocolVersion)
}

func (p *DomainParameters) Serialize() []byte {
	// Pre-allocate buffer: 8 integers, typically 3-5 bytes each in BER encoding
	buff := bytes.NewBuffer(make([]byte, 0, 40))
	p.Write(buff)
	glog.Debugf("DomainParameters: %v bytes", buff.Len())
	return buff.Bytes()
}

func (p *DomainParameters) Read(r io.Reader) {
	userData := ber.ReadDomainParameters(r)
	r = bytes.NewReader(userData)
	p.MaxChannelIds = ber.ReadInteger(r)
	p.MaxUserIds = ber.ReadInteger(r)
	p.MaxTokenIds = ber.ReadInteger(r)
	p.NumPriorities = ber.ReadInteger(r)
	p.MinThoughput = ber.ReadInteger(r)
	p.MaxHeight = ber.ReadInteger(r)
	p.MaxMCSPDUsize = ber.ReadInteger(r)
	p.ProtocolVersion = ber.ReadInteger(r)
}
