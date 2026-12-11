// bl [level]: print the built-in display's brightness (0..1), or set it.
#include <IOKit/graphics/IOGraphicsLib.h>
#include <ApplicationServices/ApplicationServices.h>
#include <stdio.h>
#include <stdlib.h>
int main(int argc, char **argv) {
	io_iterator_t it;
	if (IOServiceGetMatchingServices(MACH_PORT_NULL, IOServiceMatching("IODisplayConnect"), &it)) return 1;
	io_object_t s; int found = 0;
	while ((s = IOIteratorNext(it))) {
		float v;
		if (argc > 1) IODisplaySetFloatParameter(s, kNilOptions, CFSTR(kIODisplayBrightnessKey), atof(argv[1]));
		if (IODisplayGetFloatParameter(s, kNilOptions, CFSTR(kIODisplayBrightnessKey), &v) == 0) { printf("%f\n", v); found = 1; }
		IOObjectRelease(s);
	}
	return found ? 0 : 2;
}
