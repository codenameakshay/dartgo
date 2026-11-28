import 'package:meta/meta.dart';

final class C {}
mixin M {}
@reopen
base class D = C with M;
