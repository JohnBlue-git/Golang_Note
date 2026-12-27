#include "native.h"

#include <string.h>

int c_add_i64(int64_t left, int64_t right, int64_t *result) {
	if (result == NULL ||
		(right > 0 && left > INT64_MAX - right) ||
		(right < 0 && left < INT64_MIN - right)) {
		return 0;
	}
	*result = left + right;
	return 1;
}

int64_t c_manhattan(c_point point) {
	int64_t x = point.x;
	int64_t y = point.y;
	if (x < 0) x = -x;
	if (y < 0) y = -y;
	return x + y;
}

size_t c_string_byte_length(const char *value) {
	return strlen(value);
}
