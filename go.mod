module go_learing

go 1.24.9

// fork 自米家的一下公开包，其中部分包我们做了修改
replace (
	git.n.xiaomi.com/alecthomas/log4go => git.n.xiaomi.com/camera-p2p/mtp/mtp-go-packages/alecthomas/log4go.git v1.0.3
	//git.n.xiaomi.com/miotopen/common_thrift_client => ../common_thrift_client
	//git.n.xiaomi.com/camera-p2p/mtp/mtp-go-packages/mtp-media-client.git => ../mtp-media-client
	//git.n.xiaomi.com/camera-p2p/mtp/mtp-go-packages/mtp-utils.git => ../mtp-utils
	git.n.xiaomi.com/miot-biz/defaultkcconfig => git.n.xiaomi.com/camera-p2p/mtp/mtp-go-packages/defaultkcconfig.git v1.0.0
	git.n.xiaomi.com/miot-biz/defaultlogconfig => git.n.xiaomi.com/camera-p2p/mtp/mtp-go-packages/defaultlogconfig.git v1.0.0
	git.n.xiaomi.com/miot-biz/nice => git.n.xiaomi.com/camera-p2p/mtp/mtp-go-packages/nice.git v1.0.0
	git.n.xiaomi.com/miot/consts => git.n.xiaomi.com/camera-p2p/mtp/mtp-go-packages/consts.git v1.0.0
	git.n.xiaomi.com/miot/datastructs => git.n.xiaomi.com/camera-p2p/mtp/mtp-go-packages/datastructs.git v1.0.0
	git.n.xiaomi.com/miot/errordef => git.n.xiaomi.com/camera-p2p/mtp/mtp-go-packages/errordef.git v1.0.0
	git.n.xiaomi.com/miot/utls => git.n.xiaomi.com/camera-p2p/mtp/mtp-go-packages/utls.git v1.0.0
	git.n.xiaomi.com/miot/zip => git.n.xiaomi.com/camera-p2p/mtp/mtp-go-packages/zip.git v1.0.0
	git.n.xiaomi.com/miotopen/common_thrift_client => git.n.xiaomi.com/camera-p2p/mtp/mtp-go-packages/common_thrift_client.git v0.0.0-20240814130441-aa7a98076c83
	git.n.xiaomi.com/miotopen/go-srp => git.n.xiaomi.com/camera-p2p/mtp/mtp-go-packages/go-srp.git v1.0.0
	git.n.xiaomi.com/miotopen/log => git.n.xiaomi.com/camera-p2p/mtp/mtp-go-packages/log.git v1.0.0
	git.n.xiaomi.com/miotopen/pc => git.n.xiaomi.com/camera-p2p/mtp/mtp-go-packages/pc.git v0.0.0-20250606125022-9d4525164f7d
	git.n.xiaomi.com/miotopen/plz => git.n.xiaomi.com/camera-p2p/mtp/mtp-go-packages/plz.git v1.0.2
	git.n.xiaomi.com/miotopen/zkhelperv2 => git.n.xiaomi.com/camera-p2p/mtp/mtp-go-packages/zkhelperv2.git v1.0.17-0.20240612140125-a01d2f35be0e
)

// 米家框架中，固定需要替代的一些包
replace (
	git.apache.org/thrift.git => git.n.xiaomi.com/miotopen/thrift v0.9.4
	github.com/XiaoMi/galaxy-sdk-go => git.n.xiaomi.com/miotopen/galaxy-sdk-go v1.1.0
	github.com/XiaoMi/talos-sdk-golang => git.n.xiaomi.com/miot-biz/talos-sdk-golang v0.0.0-20210302021247-0bf1ee9fee7c
	github.com/apache/thrift => github.com/apache/thrift v0.13.0
	github.com/coreos/bbolt => go.etcd.io/bbolt v1.3.5
	github.com/coreos/etcd => github.com/coreos/etcd v3.3.13+incompatible
	github.com/coreos/go-systemd => github.com/coreos/go-systemd/v22 v22.0.0
	golang.org/x/net => golang.org/x/net v0.0.0-20200904194848-62affa334b73
	google.golang.org/grpc => git.n.xiaomi.com/miotopen/grpc-go v1.51.0-miot1.3
)

require (
	git.n.xiaomi.com/miotopen/zkhelperv2 v0.0.0-00010101000000-000000000000
	github.com/apache/thrift v0.13.0
	github.com/cihub/seelog v0.0.0-20170130134532-f561c5e57575
	github.com/gin-contrib/sessions v1.0.4
	github.com/gin-gonic/gin v1.11.0
	github.com/go-redis/redis/v8 v8.11.5
	github.com/segmentio/kafka-go v0.4.49
	github.com/teou/implmap v0.0.0-20220223051011-e99c668c6344
	github.com/teou/inji v1.1.2
)

require (
	git.n.xiaomi.com/alecthomas/log4go v1.0.3 // indirect
	git.n.xiaomi.com/bitly/go-simplejson v1.0.0 // indirect
	git.n.xiaomi.com/coocood/freecache v1.0.0 // indirect
	git.n.xiaomi.com/gopkg.in/ini.v1 v1.0.0 // indirect
	git.n.xiaomi.com/miot/consts v0.0.0-20230829034449-6cc5f0df4348 // indirect
	git.n.xiaomi.com/miot/datastructs v0.0.0-20230828094620-281f70798295 // indirect
	git.n.xiaomi.com/miot/errordef v0.0.0-20230707061825-c9ef24ecc25c // indirect
	git.n.xiaomi.com/miot/utls v0.0.0-20230828100758-9818e7b431f8 // indirect
	git.n.xiaomi.com/miot/zip v0.0.0-20230619123129-c0a20334abb6 // indirect
	git.n.xiaomi.com/miotopen/configurator v0.0.0-20230704125411-44daf00d29ed // indirect
	git.n.xiaomi.com/miotopen/ctx v0.0.0-20230829031944-93a9c412454e // indirect
	git.n.xiaomi.com/miotopen/dnscache v0.0.0-20230406114303-befcb7e12ba7 // indirect
	git.n.xiaomi.com/miotopen/errcodes v0.0.0-20230822094731-40ca431ea790 // indirect
	git.n.xiaomi.com/miotopen/go-srp v1.0.0 // indirect
	git.n.xiaomi.com/miotopen/json2 v0.0.0-20230706023031-704a62768249 // indirect
	git.n.xiaomi.com/miotopen/log v0.0.0-20230828094423-d26eccd5b4d0 // indirect
	git.n.xiaomi.com/miotopen/nullable v0.0.0-20230707031651-a75aba21f57e // indirect
	git.n.xiaomi.com/miotopen/pc v0.0.0-20230829064549-66686b7f04cb // indirect
	git.n.xiaomi.com/miotopen/plz v1.0.2 // indirect
	git.n.xiaomi.com/miotopen/staticutils v0.0.0-20240111033542-a255171f41c8 // indirect
	git.n.xiaomi.com/miotopen/transportpool v0.0.0-20230406135022-f56856806d6f // indirect
	git.n.xiaomi.com/orcaman/concurrent-map v1.0.0 // indirect
	git.n.xiaomi.com/samuel/go-zookeeper v1.0.1 // indirect
	github.com/boj/redistore v1.4.1 // indirect
	github.com/bytedance/sonic v1.14.0 // indirect
	github.com/bytedance/sonic/loader v0.3.0 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/cloudwego/base64x v0.1.6 // indirect
	github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
	github.com/emirpasic/gods v1.12.0 // indirect
	github.com/facebookgo/structtag v0.0.0-20150214074306-217e25fb9691 // indirect
	github.com/gabriel-vasile/mimetype v1.4.8 // indirect
	github.com/gin-contrib/sse v1.1.0 // indirect
	github.com/go-errors/errors v1.4.2 // indirect
	github.com/go-playground/locales v0.14.1 // indirect
	github.com/go-playground/universal-translator v0.18.1 // indirect
	github.com/go-playground/validator/v10 v10.27.0 // indirect
	github.com/goccy/go-json v0.10.5 // indirect
	github.com/goccy/go-yaml v1.18.0 // indirect
	github.com/golang/mock v1.6.0 // indirect
	github.com/golang/protobuf v1.5.3 // indirect
	github.com/gomodule/redigo v1.9.2 // indirect
	github.com/gorilla/context v1.1.2 // indirect
	github.com/gorilla/securecookie v1.1.2 // indirect
	github.com/gorilla/sessions v1.4.0 // indirect
	github.com/jolestar/go-commons-pool/v2 v2.1.1 // indirect
	github.com/json-iterator/go v1.1.12 // indirect
	github.com/klauspost/compress v1.18.0 // indirect
	github.com/klauspost/cpuid/v2 v2.3.0 // indirect
	github.com/leodido/go-urn v1.4.0 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.2 // indirect
	github.com/pelletier/go-toml/v2 v2.2.4 // indirect
	github.com/philhofer/fwd v1.1.2 // indirect
	github.com/pierrec/lz4/v4 v4.1.15 // indirect
	github.com/quic-go/qpack v0.5.1 // indirect
	github.com/quic-go/quic-go v0.54.0 // indirect
	github.com/rcrowley/go-metrics v0.0.0-20201227073835-cf1acfcdf475 // indirect
	github.com/satori/go.uuid v1.2.0 // indirect
	github.com/spaolacci/murmur3 v1.1.0 // indirect
	github.com/teou/ordered_map v1.0.0 // indirect
	github.com/tinylib/msgp v1.1.8 // indirect
	github.com/twitchyliquid64/golang-asm v0.15.1 // indirect
	github.com/ugorji/go/codec v1.3.0 // indirect
	go.uber.org/mock v0.5.0 // indirect
	golang.org/x/arch v0.20.0 // indirect
	golang.org/x/crypto v0.43.0 // indirect
	golang.org/x/mod v0.28.0 // indirect
	golang.org/x/sync v0.17.0 // indirect
	golang.org/x/tools v0.37.0 // indirect
)

require (
	github.com/samuel/go-zookeeper v0.0.0-20201211165307-7117e9ea2414
	golang.org/x/net v0.46.1-0.20251013234738-63d1a5100f82 // indirect
	golang.org/x/sys v0.37.0 // indirect
	golang.org/x/text v0.30.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20251022142026-3a174f9686a8 // indirect
	google.golang.org/grpc v1.77.0
	google.golang.org/protobuf v1.36.10
)
