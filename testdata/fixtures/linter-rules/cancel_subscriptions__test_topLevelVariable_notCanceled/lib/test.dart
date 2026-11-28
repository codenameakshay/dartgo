import 'dart:async';
late StreamSubscription subscription;
void f(Stream stream) {
  subscription = stream.listen((_) {});
}
