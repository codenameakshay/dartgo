import 'to_be_deprecated.dart';

@ToBeDeprecated('Use B instead.')
class A {}

@ToBeDeprecated()
class C {
  void foo(A a) {}
}
