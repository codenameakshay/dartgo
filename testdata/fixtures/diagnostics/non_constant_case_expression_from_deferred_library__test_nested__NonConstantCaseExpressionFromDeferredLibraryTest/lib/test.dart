import 'a.dart' deferred as a;

void f(int e) {
  switch (e) {
    case const (a.c + 1):
      break;
  }
}
