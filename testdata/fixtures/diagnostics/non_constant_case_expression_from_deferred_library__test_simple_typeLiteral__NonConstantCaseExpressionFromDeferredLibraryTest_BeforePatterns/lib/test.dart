import 'a.dart' deferred as a;

void f(Object? x) {
  switch (x) {
    case a.A:
      break;
  }
}
