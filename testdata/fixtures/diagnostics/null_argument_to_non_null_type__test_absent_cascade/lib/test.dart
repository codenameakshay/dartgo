import 'dart:async';
void f(Completer<int> c) {
  c..complete();
}
