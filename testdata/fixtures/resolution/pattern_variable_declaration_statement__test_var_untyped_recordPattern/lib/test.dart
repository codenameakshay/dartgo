void f() {
  var (a,) = g((0,));
}

T g<T>(T a) => throw 0;
