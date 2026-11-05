#include <stddef.h>

int Shield_Init(char *instance, char *key);
int Shield_State(void);

int shield_export_p837_run(void) {
	int before = Shield_State();
	int code;

	code = Shield_Init(NULL, "sk-test");
	if (code != 170) {
		return 1;
	}
	if (Shield_State() != before) {
		return 2;
	}

	code = Shield_Init("550e8400-e29b-41d4-a716-446655440000", NULL);
	if (code != 170) {
		return 3;
	}
	if (Shield_State() != before) {
		return 4;
	}

	code = Shield_Init("", "sk-test");
	if (code != 170) {
		return 5;
	}
	if (Shield_State() != before) {
		return 6;
	}

	code = Shield_Init("550e8400-e29b-41d4-a716-446655440000", "");
	if (code != 170) {
		return 7;
	}
	if (Shield_State() != before) {
		return 8;
	}

	return 0;
}
