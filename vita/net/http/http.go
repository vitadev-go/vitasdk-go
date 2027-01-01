//go:build vita

// Generated from psp2/net/http.h.
package http

import (
	"unsafe"
)

const (
	ErrorBeforeInit               ErrorCode = 0x80431001
	ErrorAlreadyInited            ErrorCode = 0x80431020
	ErrorBusy                     ErrorCode = 0x80431021
	ErrorOutOfMemory              ErrorCode = 0x80431022
	ErrorNotFound                 ErrorCode = 0x80431025
	ErrorInvalidVersion           ErrorCode = 0x8043106a
	ErrorInvalidID                ErrorCode = 0x80431100
	ErrorOutOfSize                ErrorCode = 0x80431104
	ErrorInvalidValue             ErrorCode = 0x804311fe
	ErrorInvalidURL               ErrorCode = 0x80433060
	ErrorUnknownScheme            ErrorCode = 0x80431061
	ErrorNetwork                  ErrorCode = 0x80431063
	ErrorBadResponse              ErrorCode = 0x80431064
	ErrorBeforeSend               ErrorCode = 0x80431065
	ErrorAfterSend                ErrorCode = 0x80431066
	ErrorTimeout                  ErrorCode = 0x80431068
	ErrorUnkownAuthType           ErrorCode = 0x80431069
	ErrorUnknownMethod            ErrorCode = 0x8043106b
	ErrorReadByHeadMethod         ErrorCode = 0x8043106f
	ErrorNotInCom                 ErrorCode = 0x80431070
	ErrorNoContentLength          ErrorCode = 0x80431071
	ErrorChunkEnc                 ErrorCode = 0x80431072
	ErrorTooLargeResponseHeader   ErrorCode = 0x80431073
	ErrorSSL                      ErrorCode = 0x80431075
	ErrorAborted                  ErrorCode = 0x80431080
	ErrorUnknown                  ErrorCode = 0x80431081
	ErrorParseHTTPNotFound        ErrorCode = 0x80432025
	ErrorParseHTTPInvalidResponse ErrorCode = 0x80432060
	ErrorParseHTTPInvalidValue    ErrorCode = 0x804321fe
	ErrorResolverEpacket          ErrorCode = 0x80436001
	ErrorResolverEnodns           ErrorCode = 0x80436002
	ErrorResolverEtimedout        ErrorCode = 0x80436003
	ErrorResolverEnosupport       ErrorCode = 0x80436004
	ErrorResolverEformat          ErrorCode = 0x80436005
	ErrorResolverEserverfailure   ErrorCode = 0x80436006
	ErrorResolverEnohost          ErrorCode = 0x80436007
	ErrorResolverEnotimplemented  ErrorCode = 0x80436008
	ErrorResolverEserverrefused   ErrorCode = 0x80436009
	ErrorResolverEnorecord        ErrorCode = 0x8043600a
)

const (
	HTTPSErrorCert      SErrorCode = 0x80435060
	HTTPSErrorHandshake SErrorCode = 0x80435061
	HTTPSErrorIO        SErrorCode = 0x80435062
	HTTPSErrorInternal  SErrorCode = 0x80435063
	HTTPSErrorProxy     SErrorCode = 0x80435064
)

const (
	HTTPSErrorSSLInternal       SSslErrorCode = 1
	HTTPSErrorSSLInvalidCert    SSslErrorCode = 2
	HTTPSErrorSSLCnCheck        SSslErrorCode = 4
	HTTPSErrorSSLNotAfterCheck  SSslErrorCode = 8
	HTTPSErrorSSLNotBeforeCheck SSslErrorCode = 0x10
	HTTPSErrorSSLUnknownCa      SSslErrorCode = 0x20
)

const (
	StatusCodeContinue                    Statuscode = 0x64
	StatusCodeSwitchingProtocols          Statuscode = 0x65
	StatusCodeProcessing                  Statuscode = 0x66
	StatusCodeOK                          Statuscode = 0xc8
	StatusCodeCreated                     Statuscode = 0xc9
	StatusCodeAccepted                    Statuscode = 0xca
	StatusCodeNonAuthoritativeInformation Statuscode = 0xcb
	StatusCodeNoContent                   Statuscode = 0xcc
	StatusCodeResetContent                Statuscode = 0xcd
	StatusCodePartialContent              Statuscode = 0xce
	StatusCodeMultiStatus                 Statuscode = 0xcf
	StatusCodeMultipleChoices             Statuscode = 0x12c
	StatusCodeMovedPermanently            Statuscode = 0x12d
	StatusCodeFound                       Statuscode = 0x12e
	StatusCodeSeeOther                    Statuscode = 0x12f
	StatusCodeNotModified                 Statuscode = 0x130
	StatusCodeUseProxy                    Statuscode = 0x131
	StatusCodeTemporaryRedirect           Statuscode = 0x133
	StatusCodeBadRequest                  Statuscode = 0x190
	StatusCodeUnauthorized                Statuscode = 0x191
	StatusCodePaymentRequired             Statuscode = 0x192
	StatusCodeForbiddden                  Statuscode = 0x193
	StatusCodeNotFound                    Statuscode = 0x194
	StatusCodeMethodNotAllowed            Statuscode = 0x195
	StatusCodeNotAcceptable               Statuscode = 0x196
	StatusCodeProxyAuthenticationRequired Statuscode = 0x197
	StatusCodeRequestTimeOut              Statuscode = 0x198
	StatusCodeConflict                    Statuscode = 0x199
	StatusCodeGone                        Statuscode = 0x19a
	StatusCodeLengthRequired              Statuscode = 0x19b
	StatusCodePreconditionFailed          Statuscode = 0x19c
	StatusCodeRequestEntityTooLarge       Statuscode = 0x19d
	StatusCodeRequestURITooLarge          Statuscode = 0x19e
	StatusCodeUnsupportedMediaType        Statuscode = 0x19f
	StatusCodeRequestRangeNotSatisfible   Statuscode = 0x1a0
	StatusCodeExpectationFailed           Statuscode = 0x1a1
	StatusCodeUnprocessableEntity         Statuscode = 0x1a6
	StatusCodeLocked                      Statuscode = 0x1a7
	StatusCodeFailedDependency            Statuscode = 0x1a8
	StatusCodeUpgradeRequired             Statuscode = 0x1aa
	StatusCodeInternalServerError         Statuscode = 0x1f4
	StatusCodeNotImplemented              Statuscode = 0x1f5
	StatusCodeBadGateway                  Statuscode = 0x1f6
	StatusCodeServiceUnavailable          Statuscode = 0x1f7
	StatusCodeGatewayTimeOut              Statuscode = 0x1f8
	StatusCodeHTTPVersionNotSupported     Statuscode = 0x1f9
	StatusCodeInsufficientStorage         Statuscode = 0x1fb
)

const (
	URIBuildWithScheme   UriBuildType = 1
	URIBuildWithHostname UriBuildType = 2
	URIBuildWithPort     UriBuildType = 4
	URIBuildWithPath     UriBuildType = 8
	URIBuildWithUsername UriBuildType = 0x10
	URIBuildWithPassword UriBuildType = 0x20
	URIBuildWithQuery    UriBuildType = 0x40
	URIBuildWithFragment UriBuildType = 0x80
	URIBuildWithAll      UriBuildType = 0xffff
)

const (
	HTTPSFlagServerVerify   SFlag = 1
	HTTPSFlagClientVerify   SFlag = 2
	HTTPSFlagCnCheck        SFlag = 4
	HTTPSFlagNotAfterCheck  SFlag = 8
	HTTPSFlagNotBeforeCheck SFlag = 0x10
	HTTPSFlagKnownCaCheck   SFlag = 0x20
)

const (
	MethodGet     Methods = 0
	MethodPost    Methods = 1
	MethodHead    Methods = 2
	MethodOptions Methods = 3
	MethodPut     Methods = 4
	MethodDelete  Methods = 5
	MethodTrace   Methods = 6
	MethodConnect Methods = 7
)

const (
	Version10 HttpVersion = 1
	Version11 HttpVersion = 2
)

const (
	ProxyAuto   ProxyMode = 0
	ProxyManual ProxyMode = 1
)

const (
	HeaderOverwrite AddHeaderMode = 0
	HeaderAdd       AddHeaderMode = 1
)

const (
	AuthBasic     AuthType = 0
	AuthDigest    AuthType = 1
	AuthReserved0 AuthType = 2
	AuthReserved1 AuthType = 3
	AuthReserved2 AuthType = 4
)

const (
	HTTPSSslv23 SslVersion = 0
	HTTPSSslv2  SslVersion = 1
	HTTPSSslv3  SslVersion = 2
	HTTPSTlsv1  SslVersion = 3
)

const (
	InvalidID       int32 = 0
	UsernameMaxSize int32 = 0x100
	PasswordMaxSize int32 = 0x100
)

// ErrorCode matches SceHttpErrorCode from psp2/net/http.h.
type ErrorCode uint32

// SErrorCode matches SceHttpsErrorCode from psp2/net/http.h.
type SErrorCode uint32

// SSslErrorCode matches SceHttpsSslErrorCode from psp2/net/http.h.
type SSslErrorCode uint8

// Statuscode matches SceHttpStatuscode from psp2/net/http.h.
type Statuscode uint16

// UriBuildType matches SceHttpUriBuildType from psp2/net/http.h.
type UriBuildType uint16

// SFlag matches SceHttpsFlag from psp2/net/http.h.
type SFlag uint8

// MemoryPoolStats matches SceHttpMemoryPoolStats from psp2/net/http.h.
type MemoryPoolStats struct {
	PoolSize         uint32
	MaxInuseSize     uint32
	CurrentInuseSize uint32
	Reserved         int32
}

// Methods matches SceHttpMethods from psp2/net/http.h.
type Methods uint8

// UriElement matches SceHttpUriElement from psp2/net/http.h.
type UriElement struct {
	Opaque   int32
	Scheme   *byte
	Username *byte
	Password *byte
	Hostname *byte
	Path     *byte
	Query    *byte
	Fragment *byte
	Port     uint16
	Reserved [10]uint8
}

// HttpVersion matches SceHttpHttpVersion from psp2/net/http.h.
type HttpVersion uint8

// ProxyMode matches SceHttpProxyMode from psp2/net/http.h.
type ProxyMode uint8

// AddHeaderMode matches SceHttpAddHeaderMode from psp2/net/http.h.
type AddHeaderMode uint8

// AuthType matches SceHttpAuthType from psp2/net/http.h.
type AuthType uint8

// SslVersion matches SceHttpSslVersion from psp2/net/http.h.
type SslVersion uint8

// SData matches SceHttpsData from psp2/net/http.h.
type SData struct {
	Ptr  *byte
	Size uint32
}

// SCaList matches SceHttpsCaList from psp2/net/http.h.
type SCaList struct {
	CaCerts *unsafe.Pointer
	CaNum   int32
}

// AuthInfoCallback matches SceHttpAuthInfoCallback from psp2/net/http.h.
type AuthInfoCallback = unsafe.Pointer

// RedirectCallback matches SceHttpRedirectCallback from psp2/net/http.h.
type RedirectCallback = unsafe.Pointer

// SCallback matches SceHttpsCallback from psp2/net/http.h.
type SCallback = unsafe.Pointer

// CookieRecvCallback matches SceHttpCookieRecvCallback from psp2/net/http.h.
type CookieRecvCallback = unsafe.Pointer

// CookieSendCallback matches SceHttpCookieSendCallback from psp2/net/http.h.
type CookieSendCallback = unsafe.Pointer

//go:linkname sceHttpInit sceHttpInit
func sceHttpInit(poolSize uint32) int32

func Init(poolSize uint32) int32 { return sceHttpInit(poolSize) }

//go:linkname sceHttpTerm sceHttpTerm
func sceHttpTerm() int32

func Term() int32 { return sceHttpTerm() }

//go:linkname sceHttpGetMemoryPoolStats sceHttpGetMemoryPoolStats
func sceHttpGetMemoryPoolStats(currentStat *MemoryPoolStats) int32

func GetMemoryPoolStats(currentStat *MemoryPoolStats) int32 {
	return sceHttpGetMemoryPoolStats(currentStat)
}

//go:linkname sceHttpSetAuthInfoCallback sceHttpSetAuthInfoCallback
func sceHttpSetAuthInfoCallback(id int32, cbfunc AuthInfoCallback, userArg unsafe.Pointer) int32

func SetAuthInfoCallback(id int32, cbfunc AuthInfoCallback, userArg unsafe.Pointer) int32 {
	return sceHttpSetAuthInfoCallback(id, cbfunc, userArg)
}

//go:linkname sceHttpSetAuthEnabled sceHttpSetAuthEnabled
func sceHttpSetAuthEnabled(id int32, enable int32) int32

func SetAuthEnabled(id int32, enable int32) int32 { return sceHttpSetAuthEnabled(id, enable) }

//go:linkname sceHttpGetAuthEnabled sceHttpGetAuthEnabled
func sceHttpGetAuthEnabled(id int32, enable *int32) int32

func GetAuthEnabled(id int32, enable *int32) int32 { return sceHttpGetAuthEnabled(id, enable) }

//go:linkname sceHttpSetRedirectCallback sceHttpSetRedirectCallback
func sceHttpSetRedirectCallback(id int32, cbfunc RedirectCallback, userArg unsafe.Pointer) int32

func SetRedirectCallback(id int32, cbfunc RedirectCallback, userArg unsafe.Pointer) int32 {
	return sceHttpSetRedirectCallback(id, cbfunc, userArg)
}

//go:linkname sceHttpSetAutoRedirect sceHttpSetAutoRedirect
func sceHttpSetAutoRedirect(id int32, enable int32) int32

func SetAutoRedirect(id int32, enable int32) int32 { return sceHttpSetAutoRedirect(id, enable) }

//go:linkname sceHttpGetAutoRedirect sceHttpGetAutoRedirect
func sceHttpGetAutoRedirect(id int32, enable *int32) int32

func GetAutoRedirect(id int32, enable *int32) int32 { return sceHttpGetAutoRedirect(id, enable) }

//go:linkname sceHttpSetResolveTimeOut sceHttpSetResolveTimeOut
func sceHttpSetResolveTimeOut(id int32, usec uint32) int32

func SetResolveTimeOut(id int32, usec uint32) int32 { return sceHttpSetResolveTimeOut(id, usec) }

//go:linkname sceHttpSetResolveRetry sceHttpSetResolveRetry
func sceHttpSetResolveRetry(id int32, retry int32) int32

func SetResolveRetry(id int32, retry int32) int32 { return sceHttpSetResolveRetry(id, retry) }

//go:linkname sceHttpSetConnectTimeOut sceHttpSetConnectTimeOut
func sceHttpSetConnectTimeOut(id int32, usec uint32) int32

func SetConnectTimeOut(id int32, usec uint32) int32 { return sceHttpSetConnectTimeOut(id, usec) }

//go:linkname sceHttpSetSendTimeOut sceHttpSetSendTimeOut
func sceHttpSetSendTimeOut(id int32, usec uint32) int32

func SetSendTimeOut(id int32, usec uint32) int32 { return sceHttpSetSendTimeOut(id, usec) }

//go:linkname sceHttpSetRecvTimeOut sceHttpSetRecvTimeOut
func sceHttpSetRecvTimeOut(id int32, usec uint32) int32

func SetRecvTimeOut(id int32, usec uint32) int32 { return sceHttpSetRecvTimeOut(id, usec) }

//go:linkname sceHttpSendRequest sceHttpSendRequest
func sceHttpSendRequest(reqId int32, postData unsafe.Pointer, size uint32) int32

func SendRequest(reqId int32, postData unsafe.Pointer, size uint32) int32 {
	return sceHttpSendRequest(reqId, postData, size)
}

//go:linkname sceHttpAbortRequest sceHttpAbortRequest
func sceHttpAbortRequest(reqId int32) int32

func AbortRequest(reqId int32) int32 { return sceHttpAbortRequest(reqId) }

//go:linkname sceHttpGetResponseContentLength sceHttpGetResponseContentLength
func sceHttpGetResponseContentLength(reqId int32, contentLength *uint64) int32

func GetResponseContentLength(reqId int32, contentLength *uint64) int32 {
	return sceHttpGetResponseContentLength(reqId, contentLength)
}

//go:linkname sceHttpGetStatusCode sceHttpGetStatusCode
func sceHttpGetStatusCode(reqId int32, statusCode *int32) int32

func GetStatusCode(reqId int32, statusCode *int32) int32 {
	return sceHttpGetStatusCode(reqId, statusCode)
}

//go:linkname sceHttpGetAllResponseHeaders sceHttpGetAllResponseHeaders
func sceHttpGetAllResponseHeaders(reqId int32, header **byte, headerSize *uint32) int32

func GetAllResponseHeaders(reqId int32, header **byte, headerSize *uint32) int32 {
	return sceHttpGetAllResponseHeaders(reqId, header, headerSize)
}

//go:linkname sceHttpReadData sceHttpReadData
func sceHttpReadData(reqId int32, data unsafe.Pointer, size uint32) int32

func ReadData(reqId int32, data unsafe.Pointer, size uint32) int32 {
	return sceHttpReadData(reqId, data, size)
}

//go:linkname sceHttpAddRequestHeader sceHttpAddRequestHeader
func sceHttpAddRequestHeader(id int32, name *byte, value *byte, mode uint32) int32

func AddRequestHeader(id int32, name *byte, value *byte, mode uint32) int32 {
	return sceHttpAddRequestHeader(id, name, value, mode)
}

//go:linkname sceHttpRemoveRequestHeader sceHttpRemoveRequestHeader
func sceHttpRemoveRequestHeader(id int32, name *byte) int32

func RemoveRequestHeader(id int32, name *byte) int32 { return sceHttpRemoveRequestHeader(id, name) }

//go:linkname sceHttpParseResponseHeader sceHttpParseResponseHeader
func sceHttpParseResponseHeader(header *byte, headerLen uint32, fieldStr *byte, fieldValue **byte, valueLen *uint32) int32

func ParseResponseHeader(header *byte, headerLen uint32, fieldStr *byte, fieldValue **byte, valueLen *uint32) int32 {
	return sceHttpParseResponseHeader(header, headerLen, fieldStr, fieldValue, valueLen)
}

//go:linkname sceHttpParseStatusLine sceHttpParseStatusLine
func sceHttpParseStatusLine(statusLine *byte, lineLen uint32, httpMajorVer *int32, httpMinorVer *int32, responseCode *int32, reasonPhrase **byte, phraseLen *uint32) int32

func ParseStatusLine(statusLine *byte, lineLen uint32, httpMajorVer *int32, httpMinorVer *int32, responseCode *int32, reasonPhrase **byte, phraseLen *uint32) int32 {
	return sceHttpParseStatusLine(statusLine, lineLen, httpMajorVer, httpMinorVer, responseCode, reasonPhrase, phraseLen)
}

//go:linkname sceHttpCreateTemplate sceHttpCreateTemplate
func sceHttpCreateTemplate(userAgent *byte, httpVer int32, autoProxyConf int32) int32

func CreateTemplate(userAgent *byte, httpVer int32, autoProxyConf int32) int32 {
	return sceHttpCreateTemplate(userAgent, httpVer, autoProxyConf)
}

//go:linkname sceHttpDeleteTemplate sceHttpDeleteTemplate
func sceHttpDeleteTemplate(tmplId int32) int32

func DeleteTemplate(tmplId int32) int32 { return sceHttpDeleteTemplate(tmplId) }

//go:linkname sceHttpCreateConnection sceHttpCreateConnection
func sceHttpCreateConnection(tmplId int32, serverName *byte, scheme *byte, port uint16, enableKeepalive int32) int32

func CreateConnection(tmplId int32, serverName *byte, scheme *byte, port uint16, enableKeepalive int32) int32 {
	return sceHttpCreateConnection(tmplId, serverName, scheme, port, enableKeepalive)
}

//go:linkname sceHttpCreateConnectionWithURL sceHttpCreateConnectionWithURL
func sceHttpCreateConnectionWithURL(tmplId int32, url *byte, enableKeepalive int32) int32

func CreateConnectionWithURL(tmplId int32, url *byte, enableKeepalive int32) int32 {
	return sceHttpCreateConnectionWithURL(tmplId, url, enableKeepalive)
}

//go:linkname sceHttpDeleteConnection sceHttpDeleteConnection
func sceHttpDeleteConnection(connId int32) int32

func DeleteConnection(connId int32) int32 { return sceHttpDeleteConnection(connId) }

//go:linkname sceHttpCreateRequest sceHttpCreateRequest
func sceHttpCreateRequest(connId int32, method int32, path *byte, contentLength uint64) int32

func CreateRequest(connId int32, method int32, path *byte, contentLength uint64) int32 {
	return sceHttpCreateRequest(connId, method, path, contentLength)
}

//go:linkname sceHttpCreateRequestWithURL sceHttpCreateRequestWithURL
func sceHttpCreateRequestWithURL(connId int32, method int32, url *byte, contentLength uint64) int32

func CreateRequestWithURL(connId int32, method int32, url *byte, contentLength uint64) int32 {
	return sceHttpCreateRequestWithURL(connId, method, url, contentLength)
}

//go:linkname sceHttpDeleteRequest sceHttpDeleteRequest
func sceHttpDeleteRequest(reqId int32) int32

func DeleteRequest(reqId int32) int32 { return sceHttpDeleteRequest(reqId) }

//go:linkname sceHttpSetResponseHeaderMaxSize sceHttpSetResponseHeaderMaxSize
func sceHttpSetResponseHeaderMaxSize(id int32, headerSize uint32) int32

func SetResponseHeaderMaxSize(id int32, headerSize uint32) int32 {
	return sceHttpSetResponseHeaderMaxSize(id, headerSize)
}

//go:linkname sceHttpSetRequestContentLength sceHttpSetRequestContentLength
func sceHttpSetRequestContentLength(id int32, contentLength uint64) int32

func SetRequestContentLength(id int32, contentLength uint64) int32 {
	return sceHttpSetRequestContentLength(id, contentLength)
}

//go:linkname sceHttpUriEscape sceHttpUriEscape
func sceHttpUriEscape(out *byte, require *uint32, prepare uint32, in *byte) int32

func UriEscape(out *byte, require *uint32, prepare uint32, in *byte) int32 {
	return sceHttpUriEscape(out, require, prepare, in)
}

//go:linkname sceHttpUriUnescape sceHttpUriUnescape
func sceHttpUriUnescape(out *byte, require *uint32, prepare uint32, in *byte) int32

func UriUnescape(out *byte, require *uint32, prepare uint32, in *byte) int32 {
	return sceHttpUriUnescape(out, require, prepare, in)
}

//go:linkname sceHttpUriParse sceHttpUriParse
func sceHttpUriParse(out *UriElement, srcUrl *byte, pool unsafe.Pointer, require *uint32, prepare uint32) int32

func UriParse(out *UriElement, srcUrl *byte, pool unsafe.Pointer, require *uint32, prepare uint32) int32 {
	return sceHttpUriParse(out, srcUrl, pool, require, prepare)
}

//go:linkname sceHttpUriBuild sceHttpUriBuild
func sceHttpUriBuild(out *byte, require *uint32, prepare uint32, srcElement *UriElement, option uint32) int32

func UriBuild(out *byte, require *uint32, prepare uint32, srcElement *UriElement, option uint32) int32 {
	return sceHttpUriBuild(out, require, prepare, srcElement, option)
}

//go:linkname sceHttpUriMerge sceHttpUriMerge
func sceHttpUriMerge(mergedUrl *byte, url *byte, relativeUrl *byte, require *uint32, prepare uint32, option uint32) int32

func UriMerge(mergedUrl *byte, url *byte, relativeUrl *byte, require *uint32, prepare uint32, option uint32) int32 {
	return sceHttpUriMerge(mergedUrl, url, relativeUrl, require, prepare, option)
}

//go:linkname sceHttpUriSweepPath sceHttpUriSweepPath
func sceHttpUriSweepPath(dst *byte, src *byte, srcSize uint32) int32

func UriSweepPath(dst *byte, src *byte, srcSize uint32) int32 {
	return sceHttpUriSweepPath(dst, src, srcSize)
}

//go:linkname sceHttpsLoadCert sceHttpsLoadCert
func sceHttpsLoadCert(caCertNum int32, caList **SData, cert *SData, privKey *SData) int32

func SLoadCert(caCertNum int32, caList **SData, cert *SData, privKey *SData) int32 {
	return sceHttpsLoadCert(caCertNum, caList, cert, privKey)
}

//go:linkname sceHttpsUnloadCert sceHttpsUnloadCert
func sceHttpsUnloadCert() int32

func SUnloadCert() int32 { return sceHttpsUnloadCert() }

//go:linkname sceHttpsEnableOption sceHttpsEnableOption
func sceHttpsEnableOption(sslFlags uint32) int32

func SEnableOption(sslFlags uint32) int32 { return sceHttpsEnableOption(sslFlags) }

//go:linkname sceHttpsDisableOption sceHttpsDisableOption
func sceHttpsDisableOption(sslFlags uint32) int32

func SDisableOption(sslFlags uint32) int32 { return sceHttpsDisableOption(sslFlags) }

//go:linkname sceHttpsGetSslError sceHttpsGetSslError
func sceHttpsGetSslError(id int32, errNum *int32, detail *uint32) int32

func SGetSslError(id int32, errNum *int32, detail *uint32) int32 {
	return sceHttpsGetSslError(id, errNum, detail)
}

//go:linkname sceHttpsSetSslCallback sceHttpsSetSslCallback
func sceHttpsSetSslCallback(id int32, cbfunc SCallback, userArg unsafe.Pointer) int32

func SSetSslCallback(id int32, cbfunc SCallback, userArg unsafe.Pointer) int32 {
	return sceHttpsSetSslCallback(id, cbfunc, userArg)
}

//go:linkname sceHttpsGetCaList sceHttpsGetCaList
func sceHttpsGetCaList(caList *SCaList) int32

func SGetCaList(caList *SCaList) int32 { return sceHttpsGetCaList(caList) }

//go:linkname sceHttpsFreeCaList sceHttpsFreeCaList
func sceHttpsFreeCaList(caList *SCaList) int32

func SFreeCaList(caList *SCaList) int32 { return sceHttpsFreeCaList(caList) }

//go:linkname sceHttpSetCookieEnabled sceHttpSetCookieEnabled
func sceHttpSetCookieEnabled(id int32, enable int32) int32

func SetCookieEnabled(id int32, enable int32) int32 { return sceHttpSetCookieEnabled(id, enable) }

//go:linkname sceHttpGetCookieEnabled sceHttpGetCookieEnabled
func sceHttpGetCookieEnabled(id int32, enable *int32) int32

func GetCookieEnabled(id int32, enable *int32) int32 { return sceHttpGetCookieEnabled(id, enable) }

//go:linkname sceHttpGetCookie sceHttpGetCookie
func sceHttpGetCookie(url *byte, cookie *byte, cookieLength *uint32, prepare uint32, secure int32) int32

func GetCookie(url *byte, cookie *byte, cookieLength *uint32, prepare uint32, secure int32) int32 {
	return sceHttpGetCookie(url, cookie, cookieLength, prepare, secure)
}

//go:linkname sceHttpAddCookie sceHttpAddCookie
func sceHttpAddCookie(url *byte, cookie *byte, cookieLength uint32) int32

func AddCookie(url *byte, cookie *byte, cookieLength uint32) int32 {
	return sceHttpAddCookie(url, cookie, cookieLength)
}

//go:linkname sceHttpSetCookieRecvCallback sceHttpSetCookieRecvCallback
func sceHttpSetCookieRecvCallback(id int32, cbfunc CookieRecvCallback, userArg unsafe.Pointer) int32

func SetCookieRecvCallback(id int32, cbfunc CookieRecvCallback, userArg unsafe.Pointer) int32 {
	return sceHttpSetCookieRecvCallback(id, cbfunc, userArg)
}

//go:linkname sceHttpSetCookieSendCallback sceHttpSetCookieSendCallback
func sceHttpSetCookieSendCallback(id int32, cbfunc CookieSendCallback, userArg unsafe.Pointer) int32

func SetCookieSendCallback(id int32, cbfunc CookieSendCallback, userArg unsafe.Pointer) int32 {
	return sceHttpSetCookieSendCallback(id, cbfunc, userArg)
}
