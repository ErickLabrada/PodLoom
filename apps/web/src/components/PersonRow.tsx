import { personName, type Person } from '../api/projects'
import Avatar from './Avatar'

export default function PersonRow({ person }: { person: Omit<Person, 'canManage'> }) {
  return (
    <span className="person-row" title={`@${person.username}`}>
      <Avatar name={person.username} src={person.profilePictureUrl} size={20} decorative />
      <span>{personName(person)}</span>
    </span>
  )
}
