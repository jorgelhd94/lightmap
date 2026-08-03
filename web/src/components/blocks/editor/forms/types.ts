export interface BlockFormProps<T> {
  value: T
  onChange: (next: T) => void
}
