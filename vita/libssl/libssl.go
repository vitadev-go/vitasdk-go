//go:build vita

// Generated from psp2/libssl.h.
package libssl

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
	"github.com/vitadev-go/vitasdk-go/vita/rtc"
)

const (
	ErrorBeforeInit    ErrorCode = 0x80435001
	ErrorAlreadyInited ErrorCode = 0x80435020
	ErrorOutOfMemory   ErrorCode = 0x80435022
	ErrorNotFound      ErrorCode = 0x80435025
	ErrorInternal      ErrorCode = 0x80435026
	ErrorInvalidFormat ErrorCode = 0x80435108
	ErrorInvalidValue  ErrorCode = 0x804351fe
)

const (
	SslcertIssuerAll         CertIssuer = 0
	SslcertIssuerSce         CertIssuer = 1
	SslcertIssuerVerisign    CertIssuer = 2
	SslcertIssuerGeotrust    CertIssuer = 3
	SslcertIssuerThawte      CertIssuer = 4
	SslcertIssuerComodo      CertIssuer = 5
	SslcertIssuerGlobalsign  CertIssuer = 6
	SslcertIssuerCybertrust  CertIssuer = 7
	SslcertIssuerEntrust     CertIssuer = 8
	SslcertIssuerDigicert    CertIssuer = 9
	SslcertIssuerGodaddy     CertIssuer = 10
	SslcertIssuerRSA         CertIssuer = 11
	SslcertIssuerStartcom    CertIssuer = 12
	SslcertIssuerSecom       CertIssuer = 13
	SslcertIssuerTrustwave   CertIssuer = 14
	SslcertIssuerAffirmtrust CertIssuer = 15
)

// ErrorCode matches SceSslErrorCode from psp2/libssl.h.
type ErrorCode uint32

// CertIssuer matches SceSslCertIssuer from psp2/libssl.h.
type CertIssuer uint8

// Cert is an opaque type matching SceSslCert from psp2/libssl.h.
type Cert struct{}

// CertName is an opaque type matching SceSslCertName from psp2/libssl.h.
type CertName struct{}

// CertificateAuthorityEntry matches SceSslCertificateAuthorityEntry from psp2/libssl.h.
type CertificateAuthorityEntry struct {
	PemCertificate *byte
	Next           *CertificateAuthorityEntry
}

// MemoryPoolStats matches SceSslMemoryPoolStats from psp2/libssl.h.
type MemoryPoolStats struct {
	PoolSize         uint32
	MaxInuseSize     uint32
	CurrentInuseSize uint32
	Reserved         int32
}

//go:linkname sceSslInit sceSslInit
func sceSslInit(poolSize uint32) int32

func Init(poolSize uint32) int32 { return sceSslInit(poolSize) }

//go:linkname sceSslTerm sceSslTerm
func sceSslTerm() int32

func Term() int32 { return sceSslTerm() }

//go:linkname sceSslGetMemoryPoolStats sceSslGetMemoryPoolStats
func sceSslGetMemoryPoolStats(currentStat *MemoryPoolStats) int32

func GetMemoryPoolStats(currentStat *MemoryPoolStats) int32 {
	return sceSslGetMemoryPoolStats(currentStat)
}

//go:linkname sceSslGetSerialNumber sceSslGetSerialNumber
func sceSslGetSerialNumber(sslCert *Cert, sboData **byte, sboLen *uint32) int32

func GetSerialNumber(sslCert *Cert, sboData **byte, sboLen *uint32) int32 {
	return sceSslGetSerialNumber(sslCert, sboData, sboLen)
}

//go:linkname sceSslGetNotBefore sceSslGetNotBefore
func sceSslGetNotBefore(sslCert *Cert, begin *rtc.Tick) int32

func GetNotBefore(sslCert *Cert, begin *rtc.Tick) int32 { return sceSslGetNotBefore(sslCert, begin) }

//go:linkname sceSslGetNotAfter sceSslGetNotAfter
func sceSslGetNotAfter(sslCert *Cert, limit *rtc.Tick) int32

func GetNotAfter(sslCert *Cert, limit *rtc.Tick) int32 { return sceSslGetNotAfter(sslCert, limit) }

//go:linkname sceSslGetNameEntryCount sceSslGetNameEntryCount
func sceSslGetNameEntryCount(certName *CertName) int32

func GetNameEntryCount(certName *CertName) int32 { return sceSslGetNameEntryCount(certName) }

//go:linkname sceSslGetNameEntryInfo sceSslGetNameEntryInfo
func sceSslGetNameEntryInfo(certName *CertName, entryNum int32, oidname *byte, maxOidnameLen uint32, value *byte, maxValueLen uint32, valueLen *uint32) int32

func GetNameEntryInfo(certName *CertName, entryNum int32, oidname *byte, maxOidnameLen uint32, value *byte, maxValueLen uint32, valueLen *uint32) int32 {
	return sceSslGetNameEntryInfo(certName, entryNum, oidname, maxOidnameLen, value, maxValueLen, valueLen)
}

//go:linkname sceSslGetSubjectName sceSslGetSubjectName
func sceSslGetSubjectName(sslCert *Cert) *CertName

func GetSubjectName(sslCert *Cert) *CertName { return sceSslGetSubjectName(sslCert) }

//go:linkname sceSslGetIssuerName sceSslGetIssuerName
func sceSslGetIssuerName(sslCert *Cert) *CertName

func GetIssuerName(sslCert *Cert) *CertName { return sceSslGetIssuerName(sslCert) }

//go:linkname sceSslFreeSslCertName sceSslFreeSslCertName
func sceSslFreeSslCertName(certName *CertName) int32

func FreeSslCertName(certName *CertName) int32 { return sceSslFreeSslCertName(certName) }

//go:linkname sceSslInternalGetCertificateAuthority sceSslInternalGetCertificateAuthority
func sceSslInternalGetCertificateAuthority(issuerID CertIssuer, certificateMask int32, certificateList **CertificateAuthorityEntry, buffer *byte, bufferSize common.Size, resultSize *common.Size) int32

func InternalGetCertificateAuthority(issuerID CertIssuer, certificateMask int32, certificateList **CertificateAuthorityEntry, buffer *byte, bufferSize common.Size, resultSize *common.Size) int32 {
	return sceSslInternalGetCertificateAuthority(issuerID, certificateMask, certificateList, buffer, bufferSize, resultSize)
}
