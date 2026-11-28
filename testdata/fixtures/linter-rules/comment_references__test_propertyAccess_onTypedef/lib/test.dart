import '' as self;
class A {
  int get x => 7;
}
typedef B = A;

/// Text [self.B.x].
class C {}
