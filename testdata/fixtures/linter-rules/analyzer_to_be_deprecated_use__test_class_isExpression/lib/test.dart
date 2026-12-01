import 'to_be_deprecated.dart';

@ToBeDeprecated('Use B instead.')
class A {}

bool foo(Object o) => o is A;
