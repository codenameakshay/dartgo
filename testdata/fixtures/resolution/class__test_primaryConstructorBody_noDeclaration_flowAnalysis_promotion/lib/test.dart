int? f() => 0;
class A {
  this {
    var i = f();
    if (i != null) {
      i.isEven;
    }
  }
}
