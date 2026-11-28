class Foo {}

mixin UnhappyMixin on Foo {
  String toString() => '$runtimeType';
}
