// attr KEY...: print SMCKeys.txt-style header lines (type, length, attributes).
#include <IOKit/IOKitLib.h>
#include <stdio.h>
#include <string.h>
typedef struct {
	uint32_t key;
	struct { char major, minor, build, reserved; uint16_t release; } vers;
	struct { uint16_t version, length; uint32_t cpuPLimit, gpuPLimit, memPLimit; } pLimitData;
	struct { uint32_t dataSize, dataType; char dataAttributes; } keyInfo;
	char result, status, data8;
	uint32_t data32;
	unsigned char bytes[32];
} smcParam;
int main(int argc, char **argv) {
	io_service_t svc = IOServiceGetMatchingService(MACH_PORT_NULL, IOServiceMatching("AppleSMC"));
	io_connect_t conn;
	if (!svc || IOServiceOpen(svc, mach_task_self(), 0, &conn)) return 1;
	const char *names[] = {"ATTR_PRIVATE_WRITE","ATTR_PRIVATE_READ","ATTR_ATOMIC","ATTR_CONST","ATTR_FUNCTION","ATTR_UNK","ATTR_WRITE","ATTR_READ"};
	for (int i = 1; i < argc; i++) {
		smcParam in, out; size_t sz = sizeof out;
		memset(&in, 0, sizeof in); memset(&out, 0, sizeof out);
		const unsigned char *k = (const unsigned char *)argv[i];
		in.key = k[0] << 24 | k[1] << 16 | k[2] << 8 | k[3];
		in.data8 = 9;
		if (IOConnectCallStructMethod(conn, 2, &in, sizeof in, &out, &sz) || out.result) { printf("[%s] missing\n", argv[i]); continue; }
		uint32_t t = out.keyInfo.dataType; unsigned a = (unsigned char)out.keyInfo.dataAttributes;
		char ts[5] = {t >> 24, t >> 16, t >> 8, t, 0};
		printf("[%s] type [%s] %08X len [%2u] attr [%02X] -> ", argv[i], ts, t, out.keyInfo.dataSize, a);
		int first = 1;
		for (int b = 0; b < 8; b++) if (a & (1 << b)) { printf("%s%s", first ? "" : "|", names[b]); first = 0; }
		printf("\n");
	}
	IOServiceClose(conn);
	return 0;
}
