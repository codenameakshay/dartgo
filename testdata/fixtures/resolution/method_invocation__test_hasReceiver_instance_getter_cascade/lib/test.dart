class C {
  double Function(int) get foo => 0;
}

var v = C()..foo(0) = 0;
