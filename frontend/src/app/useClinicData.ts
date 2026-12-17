import { useCallback, useEffect, useState } from 'react'
import type { ClinicData, Role } from '../data/model'
import { emptyClinic, errorMessage } from '../data/model'
import { gateway } from '../data/gateway'

export function useClinicData(role: Role) {
  const [data, setData] = useState<ClinicData>(emptyClinic)
  const [loaded, setLoaded] = useState(false)
  const [error, setError] = useState('')
  const reload = useCallback(async () => {
    setError('')
    try {
      setData(await gateway.load(role))
      setLoaded(true)
      return true
    } catch (reason) {
      setLoaded(false)
      setError(errorMessage(reason))
      return false
    }
  }, [role])

  useEffect(() => { void reload() }, [reload])

  return { data, loaded, error, setError, reload }
}
