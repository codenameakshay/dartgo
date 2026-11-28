import 'package:analyzer/src/utilities/extensions/object.dart';

int? tryInt(Object? value) => value.tryCast<int>();

List<int>? tryList(Object? value) => value.tryCast<List<int>>();
