#include "native.h"

#include <cstring>

extern "C" {
	int64_t cpp_add_i64(int64_t left, int64_t right) {
		return left + right;
	}

	int64_t cpp_manhattan(c_point point) {
		const auto x = static_cast<int64_t>(point.x);
		const auto y = static_cast<int64_t>(point.y);
		return (x < 0 ? -x : x) + (y < 0 ? -y : y);
	}

	size_t cpp_string_byte_length(const char *value) {
		return std::strlen(value);
	}
}
