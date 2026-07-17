# Public Safety Boundary

## Public foundation

The public repository may contain only generic mechanisms and invented demonstration material:

- engine and browser UI;
- schemas and package registry mechanisms;
- generic card, state, compiler, trace, result, run-profile, procedure, and migration logic;
- DemoJet, MockXML, and MockLegacy packages;
- fake intent, legacy XML, TRF, and execution fixtures;
- generic acceptance tests and documentation.

## Work-controlled overlay

The following must not be added to the public repository:

- real platform, display, screen, control, element, transition, or state definitions;
- real tool schemas, mappings, templates, tags, fields, defaults, or result structures;
- actual executable paths, network locations, environment values, or credentials;
- real procedures, tests, requirements, traceability, reusable libraries, imports, or results;
- real TRFs or other execution artifacts;
- copied internal documentation, screenshots, comments, examples, or identifiers;
- failure classifications or operational reports derived from real work.

## Release check

Before publishing a revision, review every changed file and ask:

> Could this file reveal nonpublic information about a product, tool implementation, testing process, environment, requirement, procedure, or result?

If yes, keep it in the work-controlled overlay.

The included automated lexical audit is a convenience check, not a substitute for organizational review or policy approval.
