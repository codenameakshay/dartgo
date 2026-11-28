import 'package:meta/meta.dart';

final f = [for (var _ in [1]) v];

@doNotStore
String get v => '';
