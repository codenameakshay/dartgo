import 'dart:async';
void f(Stream stream) {
  var s = stream.listen((_) {})..cancel();
}
