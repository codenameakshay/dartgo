class C {
  String foo;
  C(this.foo);
  @override
  operator ==(Object? other) {
    if (other is C) {
      var toCompare = other ?? C("");
      return toCompare.foo == foo;
    }
    return false;
  }

}
