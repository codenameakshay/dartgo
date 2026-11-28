const a = M.f;

class C {}

mixin M on C {
  static const int f = 42;
}
