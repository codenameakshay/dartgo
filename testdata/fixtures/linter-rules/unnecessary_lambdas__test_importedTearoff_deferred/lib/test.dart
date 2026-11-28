import 'b.dart' deferred as b;

void f() {
  [].where((o) => b.isB2(o));
}

