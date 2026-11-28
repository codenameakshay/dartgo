mixin M {
  @override
  bool operator ==(Object o) => false;
}

class C with M {}
