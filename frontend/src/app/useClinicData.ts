import { useCallback, useEffect, useState } from 'react'
import type { ClinicData } from '../data/model'
import { emptyClinic, errorMessage } from '../data/model'
import { gateway } from '../data/gateway'

export function useClinicData() {
  const [data, setData] = useState<ClinicData>(emptyClinic)
  const [loaded, setLoaded] = useState(false)
  const [error, setError] = useState('')
  const reload = useCallback(async () => {
    setError('')
    try {
      setData(await gateway.load())
      setLoaded(true)
      return true
    } catch (reason) {
      setLoaded(false)
      setError(errorMessage(reason))
      return false
    }
  }, [])

  useEffect(() => { void reload() }, [reload])

  return { data, loaded, error, setError, reload }
}
