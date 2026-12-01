typedef F = void Function();
class C { static const x = 1; }
void f() { print(F.foo); print(C?.x); }
