import 'package:analyzer/src/dart/element/type_constraint_gatherer.dart';

Object gatherOnce(TypeConstraintGatherer Function() gatherer) =>
    gatherer().computeConstraints();
