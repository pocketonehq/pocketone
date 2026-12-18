Source: https://pocketbase.io/jsvm/interfaces/core.ModelEvent.html

# Interface ModelEvent

**Hierarchy**

- [_sXEbJGA](https://pocketbase.io/jsvm/types/core._sXEbJGA.html)

  - ModelEvent

## Methods

### next

```ts
next(): void
```

Next calls the next hook handler.

**Returns void**

### tags

```ts
tags(): string[]
```

**Returns string[]**

## Properties

### app

```ts
app: App
```

### extra

```ts
extra: _TygojaDict
```

Extra holds any dynamic data that could be passed between event handlers.

### model

```ts
model: Model
```

### type

```ts
type: string
```

Could be any of the ModelEventType* constants, like:

- create
- update
- delete
- validate
