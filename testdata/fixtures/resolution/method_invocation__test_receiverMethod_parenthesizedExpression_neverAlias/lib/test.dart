typedef N = Never;

N get never => throw 0;

void f() {
  (never).foo();
}
