import 'b.dart' deferred as b;

void f() {
  [].where((o) => b.C.isB(o));
}

