import '' as self;
extension type A(int it) {
  int get foo => 0;
}
typedef B = A;

/// [self.B.foo]
void f() {}
