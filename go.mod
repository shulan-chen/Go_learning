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
	git.n.xiaomi.com/miotopen/configurator v0.0.0-20230704125411-44daf00d29ed
	git.n.xiaomi.com/miotopen/httpserver v0.0.0-20251224024058-08ddac21b43a
	git.n.xiaomi.com/miotopen/log v0.0.0-20241012065725-3dfcc6d5c6d4
	git.n.xiaomi.com/miotopen/zkhelperv2 v1.0.15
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
	git.n.xiaomi.com/coocood/freecache v1.0.1 // indirect
	git.n.xiaomi.com/gopkg.in/fsnotify.v1 v0.0.0-20191120082521-0c47dc8432e6 // indirect
	git.n.xiaomi.com/gopkg.in/ini.v1 v1.0.0 // indirect
	git.n.xiaomi.com/miot/consts v0.0.0-20250605113912-a859bddf489d // indirect
	git.n.xiaomi.com/miot/datastructs v0.0.0-20230828094620-281f70798295 // indirect
	git.n.xiaomi.com/miot/errordef v0.0.0-20230707061825-c9ef24ecc25c // indirect
	git.n.xiaomi.com/miot/utls v0.0.0-20230828100758-9818e7b431f8 // indirect
	git.n.xiaomi.com/miot/zip v0.0.0-20230619123129-c0a20334abb6 // indirect
	git.n.xiaomi.com/miotopen/centcfg v0.0.0-20230906011833-f2960ed71b9e // indirect
	git.n.xiaomi.com/miotopen/ctx v0.0.0-20251224022901-cc203b42ffdb // indirect
	git.n.xiaomi.com/miotopen/dnscache v0.0.0-20230406114303-befcb7e12ba7 // indirect
	git.n.xiaomi.com/miotopen/errcodes v0.0.0-20231120080811-6f4aa60c7c01 // indirect
	git.n.xiaomi.com/miotopen/go-srp v1.0.0 // indirect
	git.n.xiaomi.com/miotopen/httpstatuscode v0.0.0-20180607124627-1d7f0da35883 // indirect
	git.n.xiaomi.com/miotopen/json2 v0.0.0-20230706023031-704a62768249 // indirect
	git.n.xiaomi.com/miotopen/nullable v0.0.0-20230707031651-a75aba21f57e // indirect
	git.n.xiaomi.com/miotopen/pc v0.0.0-20240130014327-da528ad64656 // indirect
	git.n.xiaomi.com/miotopen/plz v1.0.2 // indirect
	git.n.xiaomi.com/miotopen/staticutils v0.0.0-20240111033542-a255171f41c8 // indirect
	git.n.xiaomi.com/miotopen/transportpool v0.0.0-20230406135022-f56856806d6f // indirect
	git.n.xiaomi.com/orcaman/concurrent-map v1.0.0 // indirect
	git.n.xiaomi.com/samuel/go-zookeeper v1.0.1 // indirect
	github.com/astaxie/beego v1.12.3 // indirect
	github.com/beego/bee v1.12.3 // indirect
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/boj/redistore v1.4.1 // indirect
	github.com/bytedance/sonic v1.14.0 // indirect
	github.com/bytedance/sonic/loader v0.3.0 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/cloudwego/base64x v0.1.6 // indirect
	github.com/cosiner/argv v0.1.0 // indirect
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
	github.com/emirpasic/gods v1.18.1 // indirect
	github.com/facebookgo/structtag v0.0.0-20150214074306-217e25fb9691 // indirect
	github.com/flosch/pongo2 v0.0.0-20200529170236-5abacdfa4915 // indirect
	github.com/fsnotify/fsnotify v1.4.9 // indirect
	github.com/gabriel-vasile/mimetype v1.4.8 // indirect
	github.com/gadelkareem/delve v1.4.2-0.20200619175259-dcd01330766f // indirect
	github.com/gin-contrib/sse v1.1.0 // indirect
	github.com/go-errors/errors v1.4.2 // indirect
	github.com/go-playground/locales v0.14.1 // indirect
	github.com/go-playground/universal-translator v0.18.1 // indirect
	github.com/go-playground/validator/v10 v10.27.0 // indirect
	github.com/go-sql-driver/mysql v1.5.0 // indirect
	github.com/goccy/go-json v0.10.5 // indirect
	github.com/goccy/go-yaml v1.18.0 // indirect
	github.com/golang/mock v1.6.0 // indirect
	github.com/golang/protobuf v1.5.3 // indirect
	github.com/gomodule/redigo v2.0.0+incompatible // indirect
	github.com/gorilla/context v1.1.2 // indirect
	github.com/gorilla/securecookie v1.1.2 // indirect
	github.com/gorilla/sessions v1.4.0 // indirect
	github.com/gorilla/websocket v1.4.2 // indirect
	github.com/hashicorp/golang-lru v0.5.4 // indirect
	github.com/hashicorp/hcl v1.0.0 // indirect
	github.com/jolestar/go-commons-pool/v2 v2.1.1 // indirect
	github.com/json-iterator/go v1.1.12 // indirect
	github.com/klauspost/compress v1.18.0 // indirect
	github.com/klauspost/cpuid/v2 v2.3.0 // indirect
	github.com/konsorten/go-windows-terminal-sequences v1.0.3 // indirect
	github.com/leodido/go-urn v1.4.0 // indirect
	github.com/lib/pq v1.10.9 // indirect
	github.com/magiconair/properties v1.8.1 // indirect
	github.com/mattn/go-colorable v0.0.9 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/mitchellh/mapstructure v1.1.2 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.2 // indirect
	github.com/pelletier/go-toml v1.2.0 // indirect
	github.com/pelletier/go-toml/v2 v2.2.4 // indirect
	github.com/peterh/liner v1.0.1-0.20171122030339-3681c2a91233 // indirect
	github.com/philhofer/fwd v1.1.2 // indirect
	github.com/pierrec/lz4/v4 v4.1.15 // indirect
	github.com/prometheus/client_golang v1.19.1 // indirect
	github.com/prometheus/client_model v0.5.0 // indirect
	github.com/prometheus/common v0.48.0 // indirect
	github.com/prometheus/procfs v0.12.0 // indirect
	github.com/quic-go/qpack v0.5.1 // indirect
	github.com/quic-go/quic-go v0.54.0 // indirect
	github.com/rcrowley/go-metrics v0.0.0-20201227073835-cf1acfcdf475 // indirect
	github.com/satori/go.uuid v1.2.0 // indirect
	github.com/shiena/ansicolor v0.0.0-20151119151921-a422bbe96644 // indirect
	github.com/sirupsen/logrus v1.6.0 // indirect
	github.com/smartwalle/pongo2render v1.0.1 // indirect
	github.com/spaolacci/murmur3 v1.1.0 // indirect
	github.com/spf13/afero v1.1.2 // indirect
	github.com/spf13/cast v1.3.0 // indirect
	github.com/spf13/jwalterweatherman v1.0.0 // indirect
	github.com/spf13/pflag v1.0.3 // indirect
	github.com/spf13/viper v1.7.0 // indirect
	github.com/subosito/gotenv v1.2.0 // indirect
	github.com/teou/ordered_map v1.0.0 // indirect
	github.com/tinylib/msgp v1.1.8 // indirect
	github.com/twitchyliquid64/golang-asm v0.15.1 // indirect
	github.com/ugorji/go/codec v1.3.0 // indirect
	go.opentelemetry.io/otel v1.3.0 // indirect
	go.opentelemetry.io/otel/trace v1.3.0 // indirect
	go.starlark.net v0.0.0-20190702223751-32f345186213 // indirect
	go.uber.org/mock v0.5.0 // indirect
	golang.org/x/arch v0.20.0 // indirect
	golang.org/x/crypto v0.43.0 // indirect
	golang.org/x/mod v0.28.0 // indirect
	golang.org/x/sync v0.17.0 // indirect
	golang.org/x/tools v0.37.0 // indirect
	gopkg.in/ini.v1 v1.51.0 // indirect
	gopkg.in/yaml.v2 v2.4.0 // indirect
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
