import { Children, isValidElement, type HTMLAttributes, type Ref } from 'react'
import { useRender } from '@base-ui/react/use-render'

// Form controls and sidebar links forward their props and refs to one child.
export function Slot({
  children,
  ref,
  ...props
}: HTMLAttributes<HTMLElement> & { ref?: Ref<HTMLElement> }) {
  const child = Children.only(children)
  return useRender({
    render: isValidElement(child) ? child : undefined,
    ref,
    props,
  })
}
