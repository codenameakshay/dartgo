import 'package:meta/meta.dart';

sealed class A {}

@reopen
base class B extends A {}
