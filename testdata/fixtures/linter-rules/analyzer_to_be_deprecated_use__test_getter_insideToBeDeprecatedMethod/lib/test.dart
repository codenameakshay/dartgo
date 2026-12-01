import 'to_be_deprecated.dart';

class A {
  @ToBeDeprecated('Use bar instead.')
  int get foo => 0;

  @ToBeDeprecated()
  int baz() => foo;
}
