/* A tiny C consumer of superscalar.h. Proves the cbindgen header is valid
 * C and that the static library's ABI links and round-trips from C. */
#include <assert.h>
#include <stdio.h>
#include <string.h>

#include "superscalar.h"

#define SCALAR_CONTACT_EMAIL "Contact.Email"

int main(void) {
  ScalarResult ok = scalar_parse(SCALAR_CONTACT_EMAIL, "Foo@Bar.com");
  assert(ok.ok);
  assert(ok.value.kind == ValueKind_Str);
  assert(ok.error == NULL);
  assert(ok.value.str_ptr != NULL);
  assert(strcmp(ok.value.str_ptr, "foo@bar.com") == 0);
  assert(ok.value.str_len == strlen("foo@bar.com"));
  scalar_result_free(ok);

  ScalarResult bad = scalar_parse(SCALAR_CONTACT_EMAIL, "not-an-email");
  assert(!bad.ok);
  assert(bad.error_category == ErrorCategory_Parse);
  assert(bad.error != NULL);
  scalar_result_free(bad);

  /* No built-in has a magnitude or parts: both entry points refuse. */
  ScalarResult no_magnitude = scalar_magnitude(SCALAR_CONTACT_EMAIL, "foo@bar.com");
  assert(!no_magnitude.ok);
  assert(no_magnitude.error_category == ErrorCategory_Custom);
  scalar_result_free(no_magnitude);
  ScalarResult no_parts = scalar_parts(SCALAR_CONTACT_EMAIL, "foo@bar.com");
  assert(!no_parts.ok);
  assert(no_parts.error_category == ErrorCategory_Custom);
  scalar_result_free(no_parts);

  const uint8_t bytes[16] = {[15] = 10};
  ScalarResult compact = scalar_uuid_from_bytes(bytes, sizeof(bytes));
  assert(compact.ok && strcmp(compact.value.str_ptr, "A") == 0);
  ScalarResult hex = scalar_uuid_to_hyphenated(compact.value.str_ptr);
  scalar_result_free(compact);
  assert(hex.ok && strcmp(hex.value.str_ptr, "00000000-0000-0000-0000-00000000000a") == 0);
  scalar_result_free(hex);

  /* Batch equals N singles. */
  const char *inputs[3] = {"a@b.io", "bad", "C@D.com"};
  ScalarResultArray batch = scalar_parse_batch(SCALAR_CONTACT_EMAIL, inputs, 3);
  assert(batch.len == 3);
  assert(batch.ptr[0].ok);
  assert(!batch.ptr[1].ok);
  assert(batch.ptr[2].ok);
  scalar_result_array_free(batch);

  printf("c_consumer: ABI ok\n");
  return 0;
}
