import 'package:meta/meta.dart';

final class A {}
mixin M {}

@reopen
final class B = A with M;
