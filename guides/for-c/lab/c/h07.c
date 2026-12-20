#include <stdio.h>
#include <string.h>

int main(void) {
    char s[] = "hello";
    s[0] = 'H'; /* a char array is writable */
    printf("%s, strlen %zu, sizeof %zu\n", s, strlen(s), sizeof s);

    const char *t = "h\xc3\xa9llo"; /* "héllo" in UTF-8 */
    printf("%s, strlen %zu\n", t, strlen(t));
    return 0;
}
