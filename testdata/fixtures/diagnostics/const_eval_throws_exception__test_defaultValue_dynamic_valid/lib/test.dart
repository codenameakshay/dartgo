const dynamic value = 1;
void f([int x = value]) {}
void g({num x = value}) {}
class C {
  const C([int x = value]);
  void f([covariant int x = value]) {}
}
const c = C();
