import 'dart:async';
void f(Completer<void> completer) {
  try {} catch (e) {
    completer.completeError(e);
  }
}
