mixin M<T extends num> {}

mixin M2<T extends num> on M<T> {}

class Z extends S with M2 {}

class S with M<int> {}
