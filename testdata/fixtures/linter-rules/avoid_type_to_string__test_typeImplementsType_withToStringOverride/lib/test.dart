mixin M {
  @override
  String toString() => '';
}
class Type2 with M implements Type {
  String get x => toString();
}
