void f() {
  var {true: int a} = g();
}

T g<T>() => throw 0;
