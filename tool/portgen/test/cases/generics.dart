abstract class Visitor<R> {
  R visitNum(int n);
  R visitAdd(Node a, Node b);
}

abstract class Node {
  R accept<R>(Visitor<R> v);
}

class Num extends Node {
  final int n;
  Num(this.n);
  @override
  R accept<R>(Visitor<R> v) => v.visitNum(n);
}

class Add extends Node {
  final Node a, b;
  Add(this.a, this.b);
  @override
  R accept<R>(Visitor<R> v) => v.visitAdd(a, b);
}

T pick<T extends num>(T a, T b) => a > b ? a : b;

class Holder<T extends Comparable<T>> {
  T v;
  Holder(this.v);
  bool less(Holder<T> o) => v.compareTo(o.v) < 0;
}
